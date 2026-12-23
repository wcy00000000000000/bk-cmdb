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

package logics

import (
	"sync"

	"configcenter/src/common"
	"configcenter/src/common/blog"
	"configcenter/src/common/http/rest"
	"configcenter/src/common/metadata"
	"configcenter/src/common/util"
	iamtypes "configcenter/src/scene_server/iamv3_server/iamtypes"
)

func getResourceTableName(resourceType iamtypes.TypeID) string {
	switch resourceType {
	case iamtypes.Host:
		return common.BKTableNameBaseHost
	case iamtypes.Business:
		return common.BKTableNameBaseApp
	case iamtypes.BizSet:
		return common.BKTableNameBaseBizSet
	case iamtypes.BizCustomQuery:
		return common.BKTableNameDynamicGroup
	default:
		return ""
	}
}

func isResourceIDStringType(resourceType iamtypes.TypeID) bool {
	return resourceType == iamtypes.BizCustomQuery
}

// GetResourceIDField get resource id's actual field
func GetResourceIDField(resourceType iamtypes.TypeID) string {
	switch resourceType {
	case iamtypes.Host:
		return common.BKHostIDField
	case iamtypes.BizCustomQuery:
		return common.BKFieldID
	case iamtypes.Business:
		return common.BKAppIDField
	case iamtypes.BizSet:
		return common.BKBizSetIDField
	case iamtypes.SysResourcePoolDirectory:
		return common.BKModuleIDField
	default:
		return ""
	}
}

// GetResourceNameField get resource display name's actual field
func GetResourceNameField(resourceType iamtypes.TypeID) string {
	switch resourceType {
	case iamtypes.Host:
		return common.BKHostInnerIPField
	case iamtypes.Business:
		return common.BKAppNameField
	case iamtypes.BizSet:
		return common.BKBizSetNameField
	case iamtypes.BizCustomQuery:
		return common.BKFieldName
	default:
		return ""
	}
}

func (lgc *Logics) searchAuthResource(kit *rest.Kit, param metadata.PullResourceParam, resourceType iamtypes.TypeID) (
	*metadata.PullResourceResult, error) {

	param.Collection = getResourceTableName(resourceType)
	if param.Collection == "" {
		blog.Errorf("request type %s is invalid, rid: %s", resourceType, kit.Rid)
		return nil, kit.CCError.CCErrorf(common.CCErrCommParamsIsInvalid, "type")
	}

	res, err := lgc.CoreAPI.CoreService().Auth().SearchAuthResource(kit.Ctx, kit.Header, param)
	if err != nil {
		blog.ErrorJSON("search auth resource failed, error: %s, param: %s, rid: %s", err.Error(), param, kit.Rid)
		return nil, err
	}

	if err := res.Error(); err != nil {
		blog.ErrorJSON("search auth resource failed, error: %v, param: %s, rid: %s", err, param, kit.Rid)
		return nil, res.Error()
	}
	return &res.Data, nil
}

var tenantResPoolBizIDMap sync.Map

// GetResourcePoolBizID search bizID of resource pool
func (lgc *Logics) GetResourcePoolBizID(kit *rest.Kit) (int64, error) {
	rawResPoolBizID, exists := tenantResPoolBizIDMap.Load(kit.TenantID)
	if exists {
		resourcePoolBizID, err := util.GetInt64ByInterface(rawResPoolBizID)
		if err != nil {
			blog.Errorf("parse %s resource pool biz id %v failed, err: %v, rid: %s", kit.TenantID, rawResPoolBizID, err,
				kit.Rid)
			return 0, err
		}
		return resourcePoolBizID, nil
	}

	input := &metadata.QueryCondition{
		Condition: map[string]interface{}{common.BKDefaultField: common.DefaultAppFlag},
		Page:      metadata.BasePage{Start: 0, Limit: common.BKNoLimit, Sort: common.BKAppIDField},
		Fields:    []string{common.BKAppIDField, common.TenantID},
	}

	bizResp, err := lgc.CoreAPI.CoreService().Instance().ReadInstance(kit.Ctx, kit.Header, common.BKInnerObjIDApp,
		input)
	if err != nil {
		blog.Errorf("find resource pool biz failed, err: %s, rid: %s", err.Error(), kit.Rid)
		return 0, err
	}

	if len(bizResp.Info) != 1 {
		blog.Errorf("find no resource pool biz, rid: %s", kit.Rid)
		return 0, kit.CCError.CCError(common.CCErrCommDBSelectFailed)
	}

	resourcePoolBizID, err := util.GetInt64ByInterface(bizResp.Info[0][common.BKAppIDField])
	if err != nil {
		blog.Errorf("find resource pool biz failed, parse biz id failed, biz: %v, err: %v, rid: %s",
			bizResp.Info[0][common.BKAppIDField], err, kit.Rid)
		return 0, kit.CCError.CCErrorf(common.CCErrCommInstFieldConvertFail, common.BKInnerObjIDApp,
			common.BKAppIDField, "int", err.Error())
	}

	tenantResPoolBizIDMap.Store(kit.TenantID, resourcePoolBizID)

	return resourcePoolBizID, nil
}

func (lgc *Logics) getCloudNameMapByIDs(kit *rest.Kit, cloudIDs []int64) (map[int64]string, error) {
	cloudParam := metadata.QueryCondition{
		Fields:    []string{common.BKCloudIDField, common.BKCloudNameField},
		Page:      metadata.BasePage{Limit: common.BKNoLimit},
		Condition: map[string]interface{}{common.BKCloudIDField: map[string]interface{}{common.BKDBIN: cloudIDs}},
	}
	cloudRsp, err := lgc.CoreAPI.CoreService().Instance().ReadInstance(kit.Ctx, kit.Header, common.BKInnerObjIDPlat,
		&cloudParam)
	if err != nil {
		blog.Errorf("get cloud areas failed, err: %v,cloudIDs: %+v", err, cloudIDs)
		return nil, err
	}

	cloudMap := make(map[int64]string)
	for _, cloud := range cloudRsp.Info {
		cloudID, err := util.GetInt64ByInterface(cloud[common.BKCloudIDField])
		if err != nil {
			blog.Errorf("parse cloud area id failed, err: %v,cloud: %+v", err, cloud)
			return nil, kit.CCError.CCErrorf(common.CCErrCommParamsInvalid, common.BKCloudIDField)
		}

		cloudMap[cloudID] = util.GetStrByInterface(cloud[common.BKCloudNameField])
	}

	return cloudMap, nil
}
