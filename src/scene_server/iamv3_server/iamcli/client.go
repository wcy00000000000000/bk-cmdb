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

// Package iam provides a minimal IAM v3 client for callback token check and host update.
package iam

import (
	"context"
	"fmt"
	"net/http"

	iamtypes "configcenter/src/scene_server/iamv3_server/iamtypes"
	"configcenter/src/thirdparty/apigw/apigwutil"
	"configcenter/src/thirdparty/apigw/apigwutil/user"
)

const (
	iamRequestHeader = "X-Request-Id"
)

// ClientI is the iam api gateway client used by callback service
type ClientI interface {
	GetSystemToken(ctx context.Context, header http.Header) (string, error)
	UpdateSystemConfig(ctx context.Context, header http.Header, config *SysConfig) error
}

// SysConfig iam system provider config
type SysConfig struct {
	Host string `json:"host,omitempty"`
	Auth string `json:"auth,omitempty"`
}

// System iam system info
type System struct {
	ProviderConfig *SysConfig `json:"provider_config"`
}

type iam struct {
	service *apigwutil.ApiGWSrv
	userCli user.VirtualUserClientI
}

// NewClient create iam v3 api gateway client
func NewClient(options *apigwutil.ApiGWOptions, userCli user.VirtualUserClientI) (ClientI, error) {
	service, err := apigwutil.NewApiGW(options, "apiGW.bkIamApiGatewayUrl")
	if err != nil {
		return nil, err
	}

	return &iam{
		service: service,
		userCli: userCli,
	}, nil
}

// AuthError iam auth server error
type AuthError struct {
	RequestID string
	Reason    error
}

// Error 用于错误处理
func (a *AuthError) Error() string {
	if len(a.RequestID) == 0 {
		return a.Reason.Error()
	}
	return fmt.Sprintf("iam request id: %s, err: %s", a.RequestID, a.Reason.Error())
}

// GetSystemToken get system token from iam, used to validate if request is from iam
func (i *iam) GetSystemToken(ctx context.Context, header http.Header) (string, error) {
	resp := new(struct {
		apigwutil.ApiGWBaseResponse
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	})

	h, err := user.SetBKAuthHeader(ctx, i.service.Config, header, i.userCli)
	if err != nil {
		return "", err
	}

	result := i.service.Client.Get().
		SubResourcef("/api/v1/model/systems/%s/token", iamtypes.SystemIDCMDB).
		WithContext(ctx).
		WithHeaders(h).
		Body(nil).
		Do()

	err = result.Into(resp)
	if err != nil {
		return "", err
	}

	if resp.Code != 0 {
		return "", &AuthError{
			RequestID: result.Header.Get(iamRequestHeader),
			Reason:    fmt.Errorf("code: %d, msg:%s", resp.Code, resp.Message),
		}
	}

	return resp.Data.Token, nil
}

// UpdateSystemConfig update system config in IAM, can only update provider_config.host field.
func (i *iam) UpdateSystemConfig(ctx context.Context, header http.Header, config *SysConfig) error {
	sys := new(System)
	config.Auth = "basic"
	sys.ProviderConfig = config
	resp := new(apigwutil.ApiGWBaseResponse)

	h, err := user.SetBKAuthHeader(ctx, i.service.Config, header, i.userCli)
	if err != nil {
		return err
	}

	result := i.service.Client.Put().
		SubResourcef("/api/v1/model/systems/%s", iamtypes.SystemIDCMDB).
		WithContext(ctx).
		WithHeaders(h).
		Body(sys).
		Do()

	err = result.Into(resp)
	if err != nil {
		return err
	}

	if resp.Code != 0 {
		return &AuthError{
			RequestID: result.Header.Get(iamRequestHeader),
			Reason:    fmt.Errorf("code: %d, msg:%s", resp.Code, resp.Message),
		}
	}

	return nil
}
