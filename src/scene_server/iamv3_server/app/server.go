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

// Package app start iamv3 server
package app

import (
	"context"
	"fmt"
	"sync"

	"configcenter/src/apimachinery/flowctrl"
	apimachutil "configcenter/src/apimachinery/util"
	commonauth "configcenter/src/common/auth"
	"configcenter/src/common/backbone"
	cc "configcenter/src/common/backbone/configcenter"
	"configcenter/src/common/blog"
	"configcenter/src/common/errors"
	"configcenter/src/common/types"
	"configcenter/src/scene_server/iamv3_server/app/options"
	iamcli "configcenter/src/scene_server/iamv3_server/iamcli"
	"configcenter/src/scene_server/iamv3_server/logics"
	"configcenter/src/scene_server/iamv3_server/service"
	"configcenter/src/thirdparty/apigw/apigwutil"
	"configcenter/src/thirdparty/apigw/user"
)

// Run start iamv3 callback server
func Run(ctx context.Context, cancel context.CancelFunc, op *options.ServerOption) error {
	if op.ServConf.ExConfig == "" {
		return fmt.Errorf("config file is required")
	}

	svrInfo, err := types.NewServerInfo(op.ServConf)
	if err != nil {
		return fmt.Errorf("wrap iamv3Server info failed, err: %v", err)
	}

	iamv3Server := new(IAMV3Server)
	input := &backbone.BackboneParameter{
		ConfigUpdate: iamv3Server.onConfigUpdate,
		ConfigPath:   op.ServConf.ExConfig,
		SrvRegdiscv:  backbone.SrvRegdiscv{Zk: op.ServConf.Zk},
		SrvInfo:      svrInfo,
	}
	engine, err := backbone.NewBackbone(ctx, input)
	if err != nil {
		return fmt.Errorf("new backbone failed, err: %v", err)
	}

	if !commonauth.EnableAuthorize() {
		blog.Errorf("enable auth is false, can not run iamv3 server")
		return fmt.Errorf("enable auth is false, can not run iamv3 server")
	}

	if iamv3Server.Config == nil {
		return fmt.Errorf("iamv3 server config is empty")
	}

	if err = iamv3Server.initIAMClient(engine); err != nil {
		return err
	}

	iamv3Server.Core = engine
	errors.SetGlobalCCError(engine.CCErr)

	lgc := logics.NewLogics(engine.CoreAPI)
	iamv3Server.Service = service.NewAuthService(engine, iamv3Server.iamClient, lgc, iamv3Server.Config)

	engine.SvcDisc = discoverOnlyRegister{ServiceRegisterInterface: engine.SvcDisc}
	if err = backbone.StartServer(ctx, cancel, engine, iamv3Server.Service.WebService(), true); err != nil {
		return err
	}

	select {
	case <-ctx.Done():
		blog.Infof("iamv3 server will exit!")
	}

	return nil
}

// IAMV3Server iamv3 callback server
type IAMV3Server struct {
	Core      *backbone.Engine
	Config    *options.Config
	Service   *service.AuthService
	iamClient iamcli.ClientI
}

var configLock sync.Mutex

func (s *IAMV3Server) onConfigUpdate(previous, current cc.ProcessConfig) {
	configLock.Lock()
	defer configLock.Unlock()

	if s.Config == nil {
		s.Config = new(options.Config)
	}

	if cc.IsExist("tenant.enableMultiTenantMode") {
		var err error
		s.Config.EnableMultiTenantMode, err = cc.Bool("tenant.enableMultiTenantMode")
		if err != nil {
			blog.Warnf("parse tenant.enableMultiTenantMode failed, err: %v", err)
		}
	}
}

func (s *IAMV3Server) initIAMClient(engine *backbone.Engine) error {
	config, err := apigwutil.ParseApiGWConfig("apiGW")
	if err != nil {
		return fmt.Errorf("parse api gateway config failed, err: %v", err)
	}

	httpClient, err := apimachutil.NewClient(config.TLSConfig)
	if err != nil {
		return fmt.Errorf("new api gateway http client failed, err: %v", err)
	}

	options := &apigwutil.ApiGWOptions{
		Config: config,
		Capability: apimachutil.Capability{
			Client:     httpClient,
			Throttle:   flowctrl.NewRateLimiter(2000, 2000),
			MetricOpts: apimachutil.MetricOption{Register: engine.Metric().Registry()},
		},
	}
	if options.Auth, err = apigwutil.GenDefaultAuthHeader(config); err != nil {
		return fmt.Errorf("generate api gateway auth header failed, err: %v", err)
	}

	userCli, err := user.NewClient(options)
	if err != nil {
		return fmt.Errorf("new user api gateway client failed, err: %v", err)
	}

	s.iamClient, err = iamcli.NewClient(options, userCli)
	if err != nil {
		return fmt.Errorf("new iam v3 api gateway client failed, err: %v", err)
	}
	return nil
}

// discoverOnlyRegister discovers services from zk and skips local service registration.
type discoverOnlyRegister struct {
	backbone.ServiceRegisterInterface
}

func (d discoverOnlyRegister) Register(path string, c types.ServerInfo) error { return nil }

func (d discoverOnlyRegister) ClearRegisterPath() error { return nil }
