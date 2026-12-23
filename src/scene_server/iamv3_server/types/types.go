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

// Package types TODO
package types

import (
	"encoding/json"
	"fmt"

	"configcenter/src/common/http/rest"
	iamtypes "configcenter/src/scene_server/iamv3_server/iamtypes"
)

const (
	// SuccessCode TODO
	SuccessCode = 0
	// UnauthorizedErrorCode TODO
	UnauthorizedErrorCode = 401
	// NotFoundErrorCode TODO
	NotFoundErrorCode = 404
	// InternalServerErrorCode TODO
	InternalServerErrorCode = 500

	// FetchInstanceInfoMethod TODO
	FetchInstanceInfoMethod Method = "fetch_instance_info"

	// IDField TODO
	IDField = "id"
	// NameField TODO
	NameField = "display_name"
	// IamPathField is the iam resource path field
	IamPathField = "_bk_iam_path_"
)

// Method TODO
type Method string

// PullResourceReq TODO
type PullResourceReq struct {
	Type   iamtypes.TypeID `json:"type"`
	Method Method          `json:"method"`
	Filter interface{}     `json:"filter,omitempty"`
	Page   Page            `json:"page,omitempty"`
}

// UnmarshalJSON TODO
func (req *PullResourceReq) UnmarshalJSON(raw []byte) error {
	data := struct {
		Type   iamtypes.TypeID `json:"type"`
		Method Method          `json:"method"`
		Filter json.RawMessage `json:"filter,omitempty"`
		Page   Page            `json:"page,omitempty"`
	}{}
	err := json.Unmarshal(raw, &data)
	if err != nil {
		return err
	}
	req.Type = data.Type
	req.Method = data.Method
	req.Page = data.Page
	if data.Filter == nil || len(data.Filter) == 0 {
		return nil
	}
	if data.Method != FetchInstanceInfoMethod {
		return fmt.Errorf("method %s is not supported", data.Method)
	}

	filter := FetchInstanceInfoFilter{}
	if err = json.Unmarshal(data.Filter, &filter); err != nil {
		return err
	}
	req.Filter = filter
	return nil
}

// Page TODO
type Page struct {
	Limit  int64 `json:"limit"`
	Offset int64 `json:"offset"`
}

// FetchInstanceInfoFilter TODO
type FetchInstanceInfoFilter struct {
	IDs   []string `json:"ids"`
	Attrs []string `json:"attrs,omitempty"`
}

// UpdateCallbackHostReq is the request to update IAM v3 callback host
type UpdateCallbackHostReq struct {
	Host string `json:"host"`
}

// ResourcePullMethod iam resource pull callback methods
type ResourcePullMethod struct {
	FetchInstanceInfo func(kit *rest.Kit, resourceType iamtypes.TypeID, filter *FetchInstanceInfoFilter) (
		[]map[string]interface{}, error)
}
