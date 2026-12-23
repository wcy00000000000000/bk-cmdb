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

// Package types provides types for iam
package types

// TypeID is iam resource type id
type TypeID string

const (
	// Host TODO
	Host TypeID = "host"
	// SysResourcePoolDirectory TODO
	SysResourcePoolDirectory TypeID = "sys_resource_pool_directory"
	// BizSet TODO
	BizSet TypeID = "business_set"
	// Business TODO
	Business TypeID = "biz"
	// BizCustomQuery TODO
	BizCustomQuery TypeID = "biz_custom_query"
)

const (
	// IamRequestHeader TODO
	IamRequestHeader = "X-Request-Id"

	// SystemIDCMDB TODO
	SystemIDCMDB = "bk_cmdb"

	// SystemIDIAM TODO
	SystemIDIAM = "bk_iam"
)
