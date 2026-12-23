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

package service

import (
	"fmt"
	"time"

	"configcenter/src/common"
	"configcenter/src/common/blog"
	"configcenter/src/common/http/header/util"
	"configcenter/src/common/http/rest"
	"configcenter/src/scene_server/iamv3_server/types"
)

// PullResource iam pull resource callback function, returns resource attributes or instances based on query condition
func (s *AuthService) PullResource(ctx *rest.Contexts) {
	start := time.Now()

	query := new(types.PullResourceReq)
	err := ctx.DecodeInto(query)
	if err != nil {
		ctx.RespBkError(types.InternalServerErrorCode, err.Error())
		return
	}

	defer func() {
		if time.Since(start) > time.Second {
			blog.V(4).Infof("[iam pull resource] request exceeded max latency time, cost: %dms, user: %s, body: %#v, "+
				"rid: %s", time.Since(start)/time.Millisecond, ctx.Kit.User, query, ctx.Kit.Rid)
		}
	}()

	ctx.Kit.Header = util.ConvertLegacyHeader(ctx.Kit.Header)
	method, err := s.genResourcePullMethod(query.Type)
	if err != nil {
		ctx.RespBkError(types.NotFoundErrorCode, err.Error())
		return
	}

	if query.Method != types.FetchInstanceInfoMethod {
		ctx.RespBkError(types.NotFoundErrorCode, fmt.Sprintf("method %s not found", query.Method))
		return
	}

	res, err := s.fetchInstanceInfo(ctx.Kit, method, query)
	if err != nil {
		ctx.RespBkError(types.InternalServerErrorCode, err.Error())
		return
	}

	ctx.RespBkEntity(res)
}

func (s *AuthService) fetchInstanceInfo(kit *rest.Kit, method types.ResourcePullMethod, query *types.PullResourceReq) (
	[]map[string]interface{}, error) {

	if method.FetchInstanceInfo == nil {
		return make([]map[string]interface{}, 0), nil
	}

	filter, err := s.lgc.ValidateFetchInstanceInfoRequest(kit, query)
	if err != nil {
		return nil, err
	}

	if len(filter.IDs) > common.BKMaxPageSize {
		return nil, fmt.Errorf("filter.ids length exceeds maximum limit %d", common.BKMaxPageSize)
	}

	return method.FetchInstanceInfo(kit, query.Type, filter)
}
