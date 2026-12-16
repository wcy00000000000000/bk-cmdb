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

package local

import (
	"strings"
	"testing"

	"configcenter/src/common/mapstr"
)

func TestCheckDangerousOps(t *testing.T) {
	allowed := []interface{}{
		nil,
		map[string]interface{}{"bk_host_id": 1, "$in": []interface{}{1, 2}},
		mapstr.MapStr{"$or": []interface{}{map[string]interface{}{"name": "a"}}},
		mapstr.MapStr{"bk_host_id": mapstr.MapStr{"$in": []int64{1, 2}}},
		map[string]interface{}{"ports": map[string]interface{}{"$elemMatch": map[string]interface{}{"$gt": 1}}},
		mapstr.MapStr{"$and": []mapstr.MapStr{{"name": mapstr.MapStr{"$regex": "^a"}}}},
		map[string]interface{}{"bk_host_id": map[string]interface{}{"$eq": map[string]interface{}{"$where": "1"}}},
		mapstr.MapStr{"ports": mapstr.MapStr{"$elemMatch": mapstr.MapStr{"$where": "1"}}},
		map[string]interface{}{"$in": []interface{}{map[string]interface{}{"$function": "x"}}},
		mapstr.MapStr{"$cond": mapstr.MapStr{"then": 1}},
		map[string]interface{}{"$let": map[string]interface{}{"in": 1}},
	}
	for _, filter := range allowed {
		if err := checkDangerousOps(filter); err != nil {
			t.Fatalf("filter %#v should be allowed, err: %v", filter, err)
		}
	}

	forbidden := []interface{}{
		map[string]interface{}{"$where": "this.a == 1"},
		mapstr.MapStr{"$expr": map[string]interface{}{"$gt": []interface{}{1, 0}}},
		map[string]interface{}{"$or": []interface{}{map[string]interface{}{"$where": "1"}}},
		mapstr.MapStr{"$and": []interface{}{mapstr.MapStr{"$function": "x"}}},
		mapstr.MapStr{"$and": []mapstr.MapStr{{"$where": "1"}}},
		map[string]interface{}{"$or": []map[string]interface{}{{"$expr": 1}}},
		mapstr.MapStr{"$nor": []mapstr.MapStr{{"$accumulator": "x"}}},
		map[string]interface{}{"$and": []interface{}{
			map[string]interface{}{"$or": []interface{}{map[string]interface{}{"$where": "1"}}},
		}},
	}
	for _, filter := range forbidden {
		err := checkDangerousOps(filter)
		if err == nil || !strings.Contains(err.Error(), "forbidden") {
			t.Fatalf("filter %#v should be forbidden, err: %v", filter, err)
		}
	}

	nested := interface{}(nil)
	for i := 0; i < maxDangerousOpDepth+2; i++ {
		nested = map[string]interface{}{"$or": []interface{}{nested}}
	}
	if err := checkDangerousOps(nested); err == nil || !strings.Contains(err.Error(), "exceeds limit") {
		t.Fatalf("deep filter should exceed the depth limit, err: %v", err)
	}
}
