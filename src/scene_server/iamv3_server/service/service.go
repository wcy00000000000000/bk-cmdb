/*
 * Tencent is pleased to support the open source community by making
 * 蓝鲸智云 - 配置平台 (BlueKing - Configuration System) available.
 * Copyright (C) 2017 Tencent. All rights reserved.
 * Licensed under the MIT License (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at http://opensource.org/licenses/MIT
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on
 * an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the
 * specific language governing permissions and limitations under the License.
 * We undertake not to change the open source license (MIT license) applicable
 * to the current version of the project delivered to anyone in the future.
 */

// Package service provides iamv3 callback http service
package service

import (
	"context"
	"net/http"
	"time"

	"configcenter/pkg/tenant/tools"
	"configcenter/src/common"
	"configcenter/src/common/auth"
	"configcenter/src/common/backbone"
	"configcenter/src/common/blog"
	httpheader "configcenter/src/common/http/header"
	"configcenter/src/common/http/rest"
	"configcenter/src/common/metadata"
	"configcenter/src/common/util"
	"configcenter/src/common/webservice/restfulservice"
	"configcenter/src/scene_server/iamv3_server/app/options"
	iamcli "configcenter/src/scene_server/iamv3_server/iamcli"
	iamtypes "configcenter/src/scene_server/iamv3_server/iamtypes"
	"configcenter/src/scene_server/iamv3_server/logics"
	"configcenter/src/scene_server/iamv3_server/types"
	"configcenter/src/thirdparty/logplatform/opentelemetry"

	"github.com/emicklei/go-restful/v3"
)

// AuthService iamv3 callback service
type AuthService struct {
	engine    *backbone.Engine
	iamClient iamcli.ClientI
	lgc       *logics.Logics
	config    *options.Config
}

// NewAuthService create iamv3 callback service
func NewAuthService(engine *backbone.Engine, iamClient iamcli.ClientI, lgc *logics.Logics,
	config *options.Config) *AuthService {
	return &AuthService{
		engine:    engine,
		iamClient: iamClient,
		lgc:       lgc,
		config:    config,
	}
}

func (s *AuthService) checkRequestFromIamFilter() func(req *restful.Request, resp *restful.Response,
	chain *restful.FilterChain) {
	return func(req *restful.Request, resp *restful.Response, chain *restful.FilterChain) {
		if !auth.EnableAuthorize() {
			chain.ProcessFilter(req, resp)
			return
		}

		tenantID, err := tools.ValidateDisableTenantMode(httpheader.GetTenantID(req.Request.Header),
			s.config.EnableMultiTenantMode)
		if err != nil {
			_ = resp.WriteAsJson(metadata.BkBaseResp{Code: types.InternalServerErrorCode, Message: err.Error()})
			return
		}
		httpheader.SetTenantID(req.Request.Header, tenantID)

		isAuthorized, err := checkRequestAuthorization(s.iamClient, req.Request)
		if err != nil {
			rsp := metadata.BkBaseResp{
				Code:    types.InternalServerErrorCode,
				Message: err.Error(),
			}
			_ = resp.WriteAsJson(rsp)
			return
		}
		if !isAuthorized {
			rsp := metadata.BkBaseResp{
				Code:    types.UnauthorizedErrorCode,
				Message: "request not from iam",
			}
			_ = resp.WriteAsJson(rsp)
			return
		}

		rid := req.Request.Header.Get(iamtypes.IamRequestHeader)
		resp.Header().Set(iamtypes.IamRequestHeader, rid)
		if rid == "" {
			if rid = httpheader.GetRid(req.Request.Header); rid == "" {
				rid = util.GenerateRID()
			}
		}
		httpheader.SetRid(req.Request.Header, rid)
		httpheader.SetRid(resp.Header(), rid)

		httpheader.SetLanguage(req.Request.Header, req.Request.Header.Get("Blueking-Language"))

		req.Request.Header = util.SetHTTPReadPreference(req.Request.Header, common.SecondaryPreferredMode)

		user := httpheader.GetUser(req.Request.Header)
		if len(user) == 0 {
			httpheader.SetUser(req.Request.Header, "auth")
		}

		chain.ProcessFilter(req, resp)
	}
}

var iamToken = struct {
	token            string
	tokenRefreshTime time.Time
}{}

func checkRequestAuthorization(iamClient iamcli.ClientI, req *http.Request) (bool, error) {
	rid := req.Header.Get(iamtypes.IamRequestHeader)
	name, pwd, ok := req.BasicAuth()
	if !ok || name != iamtypes.SystemIDIAM {
		blog.Errorf("request have no basic authorization, rid: %s", rid)
		return false, nil
	}
	if iamToken.token != "" && time.Since(iamToken.tokenRefreshTime) <= time.Minute && pwd == iamToken.token {
		return true, nil
	}
	var err error
	iamToken.token, err = iamClient.GetSystemToken(context.Background(), req.Header)
	if err != nil {
		blog.Errorf("check request authorization get system token failed, error: %s, rid: %s", err.Error(), rid)
		return false, err
	}
	iamToken.tokenRefreshTime = time.Now()
	if pwd == iamToken.token {
		return true, nil
	}
	blog.Errorf("request password not match system token, rid: %s", rid)
	return false, nil
}

// WebService returns iamv3 callback webservice
func (s *AuthService) WebService() *restful.Container {
	api := new(restful.WebService)
	api.Path("/auth/v3")
	api.Filter(s.engine.Metric().RestfulMiddleWare)
	api.Filter(s.checkRequestFromIamFilter())
	api.Produces(restful.MIME_JSON)

	s.initResourcePull(api)

	container := restful.NewContainer()
	opentelemetry.AddOtlpFilter(container)
	container.Add(api)

	commonAPI := new(restful.WebService).Produces(restful.MIME_JSON)
	commonAPI.Route(commonAPI.GET("/healthz").To(s.Healthz))
	commonAPI.Route(commonAPI.GET("/version").To(restfulservice.Version))
	container.Add(commonAPI)

	s.initCallbackHost(container)

	return container
}

func (s *AuthService) initCallbackHost(container *restful.Container) {
	api := new(restful.WebService)
	api.Filter(s.engine.Metric().RestfulMiddleWare)
	api.Produces(restful.MIME_JSON)

	utility := rest.NewRestUtility(rest.Config{
		ErrorIf:  s.engine.CCErr,
		Language: s.engine.Language,
	})
	utility.AddHandler(rest.Action{Verb: http.MethodPut, Path: "/update/callback_host", Handler: s.UpdateCallbackHost})
	utility.AddToRestfulWebService(api)
	container.Add(api)
}

func (s *AuthService) initResourcePull(api *restful.WebService) {
	utility := rest.NewRestUtility(rest.Config{
		ErrorIf:  s.engine.CCErr,
		Language: s.engine.Language,
	})

	utility.AddHandler(rest.Action{Verb: http.MethodPost, Path: "/find/resource", Handler: s.PullResource})
	utility.AddToRestfulWebService(api)
}
