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
	"encoding/json"
	"net/http"
	"strconv"

	"configcenter/src/common"
	"configcenter/src/common/blog"
	"configcenter/src/common/http/rest"
	"configcenter/src/common/metadata"

	"github.com/gin-gonic/gin"
)

func (s *Service) initResourceCount(ws *gin.Engine) {
	ws.POST("/count/service_instance/processes", s.CountProcessesBySvcInst)
	ws.POST("/count/set_template/:set_template_id/service_template/hosts", s.CountHostsBySvcTmpl)
}

// CountProcessesBySvcInst count processes by service instances ** ONLY FOR UI **
func (s *Service) CountProcessesBySvcInst(c *gin.Context) {
	kit := rest.NewKitFromHeader(c.Request.Header, s.CCErr)

	opt := new(metadata.CountByIDsOption)
	if err := json.NewDecoder(c.Request.Body).Decode(opt); err != nil {
		c.JSON(http.StatusOK, metadata.BaseResp{Code: common.CCErrCommHTTPReadBodyFailed, ErrMsg: err.Error()})
		return
	}

	if rawErr := opt.Validate(); rawErr.ErrCode != 0 {
		c.JSON(http.StatusOK, metadata.BaseResp{Code: rawErr.ErrCode, ErrMsg: rawErr.ToCCError(kit.CCError).Error()})
		return
	}

	result, err := s.ApiCli.CountProcessesBySvcInst(kit.Ctx, kit.Header, opt)
	if err != nil {
		blog.Errorf("count processes by service instances failed, err: %v, opt: %+v, rid: %s", err, opt, kit.Rid)
		c.JSON(http.StatusOK, metadata.BaseResp{Code: err.GetCode(), ErrMsg: err.Error()})
		return
	}

	c.JSON(http.StatusOK, metadata.NewSuccessResp(result))
}

// CountHostsBySvcTmpl count hosts by service templates ** ONLY FOR UI **
func (s *Service) CountHostsBySvcTmpl(c *gin.Context) {
	kit := rest.NewKitFromHeader(c.Request.Header, s.CCErr)

	opt := new(metadata.CountByIDsOption)
	if err := json.NewDecoder(c.Request.Body).Decode(opt); err != nil {
		c.JSON(http.StatusOK, metadata.BaseResp{Code: common.CCErrCommHTTPReadBodyFailed, ErrMsg: err.Error()})
		return
	}

	if rawErr := opt.Validate(); rawErr.ErrCode != 0 {
		c.JSON(http.StatusOK, metadata.BaseResp{Code: rawErr.ErrCode, ErrMsg: rawErr.ToCCError(kit.CCError).Error()})
		return
	}

	setTmplIDStr := c.Param(common.BKSetTemplateIDField)
	setTmplID, rawErr := strconv.ParseInt(setTmplIDStr, 10, 64)
	if rawErr != nil {
		blog.Errorf("convert set template id(%s) to int64 failed, err: %v, rid: %s", setTmplIDStr, rawErr, kit.Rid)
		c.JSON(http.StatusOK, metadata.BaseResp{Code: common.CCErrCommParamsIsInvalid, ErrMsg: rawErr.Error()})
		return
	}

	result, err := s.ApiCli.CountHostsBySvcTmpl(kit.Ctx, kit.Header, setTmplID, opt)
	if err != nil {
		blog.Errorf("count hosts by service templates failed, err: %v, set template: %d, opt: %+v, rid: %s", err,
			setTmplID, opt, kit.Rid)
		c.JSON(http.StatusOK, metadata.BaseResp{Code: err.GetCode(), ErrMsg: err.Error()})
		return
	}

	c.JSON(http.StatusOK, metadata.NewSuccessResp(result))
}
