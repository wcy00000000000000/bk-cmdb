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
	"net/http"
	"strconv"

	"configcenter/pkg/inst/logics"
	"configcenter/src/common"
	"configcenter/src/common/blog"
	"configcenter/src/common/errors"
	httpheader "configcenter/src/common/http/header"
	"configcenter/src/common/http/rest"
	"configcenter/src/common/mapstr"
	"configcenter/src/common/metadata"
	"configcenter/src/common/util"

	"github.com/emicklei/go-restful/v3"
)

// CountInstance count instance.
func (s *service) CountInstance(req *restful.Request, resp *restful.Response) {
	// only allow calling from web-server
	if !httpheader.IsReqFromWeb(req.Request.Header) {
		resp.WriteAsJson(&metadata.BaseResp{
			Result: false,
			Code:   common.CCErrCommAuthNotHavePermission,
			ErrMsg: "not allowed to call count api",
		})
		return
	}

	kit := rest.NewKitFromHeader(req.Request.Header, s.engine.CCErr)
	objID := req.PathParameter("bk_obj_id")

	tableName, err := logics.GetObjInstTableFromCache(kit, s.clientSet, objID)
	if err != nil {
		blog.Errorf("get object(%s) instance table name failed, err: %v, rid: %s", objID, err, kit.Rid)
		resp.WriteError(http.StatusOK, &metadata.RespError{Msg: err})
		return
	}

	filter := make(map[string]interface{})
	if objID == common.BKInnerObjIDApp {
		filter = map[string]interface{}{
			common.BKDefaultField:    common.DefaultFlagDefaultValue,
			common.BKDataStatusField: map[string]interface{}{common.BKDBNE: common.DataStatusDisabled},
		}
	}

	counts, err := s.engine.CoreAPI.CoreService().Count().GetCountByFilter(kit.Ctx, kit.Header, tableName,
		[]map[string]interface{}{filter})
	if err != nil {
		blog.Errorf("get %s instance count failed, err: %v, rid: %s", objID, err, kit.Rid)
		resp.WriteError(http.StatusOK, &metadata.RespError{Msg: err})
		return
	}

	if len(counts) != 1 {
		blog.Errorf("get %s instance count returns invalid result: %v, rid: %s", objID, counts, kit.Rid)
		resp.WriteError(http.StatusOK, &metadata.RespError{Msg: kit.CCError.Error(common.CCErrCommDBSelectFailed)})
		return
	}

	resp.WriteEntity(metadata.NewSuccessResp(counts[0]))
}

// CountProcessesBySvcInst counts processes by service instances. Only for UI.
func (s *service) CountProcessesBySvcInst(req *restful.Request, resp *restful.Response) {
	kit := rest.NewKitFromHeader(req.Request.Header, s.engine.CCErr)

	opt := new(metadata.CountByIDsOption)
	if err := req.ReadEntity(opt); err != nil {
		resp.WriteError(http.StatusOK, &metadata.RespError{Msg: kit.CCError.Error(common.CCErrCommHTTPReadBodyFailed)})
		return
	}
	if rawErr := opt.Validate(); rawErr.ErrCode != 0 {
		resp.WriteError(http.StatusOK, &metadata.RespError{Msg: rawErr.ToCCError(kit.CCError)})
		return
	}

	cntOpt := &metadata.GroupRelResByIDsOption{
		IDs:      opt.IDs,
		IDField:  common.BKServiceInstanceIDField,
		RelField: common.BKProcessIDField,
	}
	idMap, err := s.engine.CoreAPI.CoreService().Common().GroupRelResByIDs(kit.Ctx, kit.Header,
		metadata.ProcInstRelGroupByRes, cntOpt)
	if err != nil {
		blog.Errorf("count processes by service instances failed, err: %v, opt: %+v, rid: %s", err, cntOpt, kit.Rid)
		resp.WriteError(http.StatusOK, &metadata.RespError{Msg: err})
		return
	}

	result := make([]metadata.IDCountInfo, len(opt.IDs))
	for i, id := range opt.IDs {
		result[i] = metadata.IDCountInfo{
			ID:    id,
			Count: len(idMap[id]),
		}
	}
	resp.WriteEntity(metadata.NewSuccessResp(result))
}

// CountHostsBySvcTmpl counts hosts by service templates under one set template. Only for UI.
func (s *service) CountHostsBySvcTmpl(req *restful.Request, resp *restful.Response) {
	kit := rest.NewKitFromHeader(req.Request.Header, s.engine.CCErr)

	opt := new(metadata.CountByIDsOption)
	if err := req.ReadEntity(opt); err != nil {
		resp.WriteError(http.StatusOK, &metadata.RespError{Msg: kit.CCError.Error(common.CCErrCommHTTPReadBodyFailed)})
		return
	}
	if rawErr := opt.Validate(); rawErr.ErrCode != 0 {
		resp.WriteError(http.StatusOK, &metadata.RespError{Msg: rawErr.ToCCError(kit.CCError)})
		return
	}

	setTmplIDStr := req.PathParameter(common.BKSetTemplateIDField)
	setTmplID, rawErr := strconv.ParseInt(setTmplIDStr, 10, 64)
	if rawErr != nil {
		blog.Errorf("convert set template id(%s) to int64 failed, err: %v, rid: %s", setTmplIDStr, rawErr, kit.Rid)
		resp.WriteError(http.StatusOK, &metadata.RespError{
			Msg: kit.CCError.CCErrorf(common.CCErrCommParamsIsInvalid, common.BKSetTemplateIDField),
		})
		return
	}

	result, err := s.countHostsBySvcTmpl(kit, setTmplID, opt)
	if err != nil {
		resp.WriteError(http.StatusOK, &metadata.RespError{Msg: err})
		return
	}
	resp.WriteEntity(metadata.NewSuccessResp(result))
}

func (s *service) countHostsBySvcTmpl(kit *rest.Kit, setTmplID int64, opt *metadata.CountByIDsOption) (
	[]metadata.IDCountInfo, errors.CCErrorCoder) {

	moduleOpt := &metadata.GroupRelResByIDsOption{
		IDs:       opt.IDs,
		IDField:   common.BKServiceTemplateIDField,
		RelField:  common.BKModuleIDField,
		ExtraCond: mapstr.MapStr{common.BKSetTemplateIDField: setTmplID},
	}
	moduleMap, err := s.engine.CoreAPI.CoreService().Common().GroupRelResByIDs(kit.Ctx, kit.Header,
		metadata.ModuleGroupByRes, moduleOpt)
	if err != nil {
		blog.Errorf("group modules by service templates failed, err: %v, opt: %+v, rid: %s", err, moduleOpt, kit.Rid)
		return nil, err
	}

	if len(moduleMap) == 0 {
		result := make([]metadata.IDCountInfo, len(opt.IDs))
		for i, id := range opt.IDs {
			result[i] = metadata.IDCountInfo{ID: id, Count: 0}
		}
		return result, nil
	}

	allModuleIDs := make([]int64, 0)
	moduleTmplMap := make(map[int64]int64)
	for svcTemp, moduleIDVal := range moduleMap {
		moduleIDs, err := util.SliceInterfaceToInt64(moduleIDVal)
		if err != nil {
			blog.Errorf("convert module ids(%+v) to int64 failed, err: %v, rid: %s", moduleIDVal, err, kit.Rid)
			return nil, kit.CCError.CCErrorf(common.CCErrCommParamsIsInvalid, common.BKModuleIDField)
		}
		allModuleIDs = append(allModuleIDs, moduleIDs...)
		for _, moduleID := range moduleIDs {
			moduleTmplMap[moduleID] = svcTemp
		}
	}

	relOpt := &metadata.GroupRelResByIDsOption{
		IDField:  common.BKModuleIDField,
		RelField: common.BKHostIDField,
	}
	total := len(allModuleIDs)
	allRelMap := make(map[int64][]interface{})
	for start := 0; start < total; start += common.BKMaxUpdateOrCreatePageSize {
		if total-start >= common.BKMaxUpdateOrCreatePageSize {
			relOpt.IDs = allModuleIDs[start : start+common.BKMaxUpdateOrCreatePageSize]
		} else {
			relOpt.IDs = allModuleIDs[start:total]
		}
		relMap, err := s.engine.CoreAPI.CoreService().Common().GroupRelResByIDs(kit.Ctx, kit.Header,
			metadata.ModuleHostRelGroupByRes, relOpt)
		if err != nil {
			blog.Errorf("group host relations by modules failed, err: %v, opt: %+v, rid: %s", err, relOpt, kit.Rid)
			return nil, err
		}
		for moduleID, hostIDVal := range relMap {
			allRelMap[moduleID] = append(allRelMap[moduleID], hostIDVal...)
		}
	}

	tmplHostMap := make(map[int64][]int64)
	for moduleID, hostIDVal := range allRelMap {
		hostIDs, err := util.SliceInterfaceToInt64(hostIDVal)
		if err != nil {
			blog.Errorf("convert host ids(%+v) to int64 failed, err: %v, rid: %s", hostIDVal, err, kit.Rid)
			return nil, kit.CCError.CCErrorf(common.CCErrCommParamsIsInvalid, common.BKHostIDField)
		}
		tmplID := moduleTmplMap[moduleID]
		tmplHostMap[tmplID] = append(tmplHostMap[tmplID], hostIDs...)
	}

	result := make([]metadata.IDCountInfo, len(opt.IDs))
	for i, id := range opt.IDs {
		hostIDs := util.IntArrayUnique(tmplHostMap[id])
		result[i] = metadata.IDCountInfo{ID: id, Count: len(hostIDs)}
	}
	return result, nil
}
