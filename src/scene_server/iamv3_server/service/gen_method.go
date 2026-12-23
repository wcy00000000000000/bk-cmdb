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

	"configcenter/src/common"
	"configcenter/src/common/http/rest"
	iamtypes "configcenter/src/scene_server/iamv3_server/iamtypes"
	"configcenter/src/scene_server/iamv3_server/types"
)

// genResourcePullMethod generate iam callback methods for input resource type
func (s *AuthService) genResourcePullMethod(resourceType iamtypes.TypeID) (types.ResourcePullMethod, error) {
	switch resourceType {
	case iamtypes.Host:
		return types.ResourcePullMethod{FetchInstanceInfo: s.lgc.FetchHostInfo}, nil
	case iamtypes.Business:
		return types.ResourcePullMethod{
			FetchInstanceInfo: func(kit *rest.Kit, resourceType iamtypes.TypeID,
				filter *types.FetchInstanceInfoFilter) ([]map[string]interface{}, error) {
				extraCond := map[string]interface{}{
					common.BKDefaultField: map[string]interface{}{
						common.BKDBNE: common.DefaultAppFlag,
					},
				}
				return s.lgc.FetchInstanceInfo(kit, resourceType, filter, extraCond)
			},
		}, nil
	case iamtypes.BizSet, iamtypes.BizCustomQuery:
		return types.ResourcePullMethod{
			FetchInstanceInfo: func(kit *rest.Kit, resourceType iamtypes.TypeID,
				filter *types.FetchInstanceInfoFilter) ([]map[string]interface{}, error) {
				return s.lgc.FetchInstanceInfo(kit, resourceType, filter, nil)
			},
		}, nil
	default:
		return types.ResourcePullMethod{}, fmt.Errorf("gen method failed: unsupported resource type: %s", resourceType)
	}
}
