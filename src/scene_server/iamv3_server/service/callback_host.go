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
	"configcenter/src/common"
	"configcenter/src/common/blog"
	headerutil "configcenter/src/common/http/header/util"
	"configcenter/src/common/http/rest"
	iamcli "configcenter/src/scene_server/iamv3_server/iamcli"
	"configcenter/src/scene_server/iamv3_server/types"
)

// UpdateCallbackHost update IAM v3 system callback host only
func (s *AuthService) UpdateCallbackHost(ctx *rest.Contexts) {
	req := new(types.UpdateCallbackHostReq)
	if err := ctx.DecodeInto(req); err != nil {
		ctx.RespAutoError(err)
		return
	}

	if req.Host == "" {
		blog.Errorf("update iam v3 callback host failed, host is empty, rid: %s", ctx.Kit.Rid)
		ctx.RespErrorCodeOnly(common.CCErrCommParamsNeedSet, "host")
		return
	}

	header := headerutil.GenDefaultHeader()
	if err := s.iamClient.UpdateSystemConfig(ctx.Kit.Ctx, header, &iamcli.SysConfig{Host: req.Host}); err != nil {
		blog.Errorf("update iam v3 callback host %s failed, err: %v, rid: %s", req.Host, err, ctx.Kit.Rid)
		ctx.RespAutoError(ctx.Kit.CCError.CCErrorf(common.CCErrCommHTTPDoRequestFailed))
		return
	}

	blog.Infof("update iam v3 callback host success, host: %s, rid: %s", req.Host, ctx.Kit.Rid)
	ctx.RespEntity(nil)
}
