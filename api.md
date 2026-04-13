# 数据分析页 API 接口文档（Go + Gin + GORM + PostgreSQL）

## 1. 文档说明
- 页面名称：全院血糖管理数据统计平台
- 技术栈：Go 1.26 + Gin + GORM + PostgreSQL
- 接口前缀：`/api/v1/data-analysis`
- 数据格式：`application/json; charset=utf-8`
- 日期格式：`YYYY-MM-DD`（时区：`Asia/Shanghai`）

### 1.1 统一响应结构
```json
{
  "code": 0,
  "message": "success",
  "data": {},
  "traceId": "b9f5f64f0f2f4fdca6431e2acbe9c5f4"
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| code | integer | 业务状态码，`0` 表示成功 |
| message | string | 响应消息 |
| data | object | 业务数据 |
| traceId | string | 请求追踪 ID（由 Gin 中间件注入） |

### 1.2 通用错误码
| code | 说明 |
| --- | --- |
| 0 | 成功 |
| 40001 | 参数校验失败 |
| 40002 | 日期格式错误 |
| 40003 | 枚举值非法 |
| 40401 | 医院不存在 |
| 50000 | 系统内部错误 |

---

## 2. 后端实现约定

### 2.1 Gin 路由清单
| Method | Path | Handler（建议） |
| --- | --- | --- |
| GET | `/overview` | `GetOverview` |
| GET | `/patient-structure` | `GetPatientStructure` |
| GET | `/ward-warning-rank` | `GetWardWarningRank` |
| GET | `/managed-ward-list` | `GetManagedWardList` |
| GET | `/glucose-analysis` | `GetGlucoseAnalysis` |
| GET | `/ward-abnormal-rank` | `GetWardAbnormalRank` |
| GET | `/abnormal-patient-panels` | `GetAbnormalPatientPanels` |

### 2.2 PostgreSQL 核心表（GORM 映射建议）

#### `hospitals`
| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| id | uuid | PK | 医院 ID |
| name | varchar(128) | not null | 医院名称 |

#### `wards`
| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| id | uuid | PK | 病区 ID |
| hospital_id | uuid | not null, FK | 医院 ID |
| name | varchar(128) | not null | 病区名称 |

#### `patients`
| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| id | uuid | PK | 患者 ID |
| hospital_id | uuid | not null, FK | 医院 ID |
| ward_id | uuid | not null, FK | 病区 ID |
| name | varchar(64) | not null | 患者姓名 |
| gender | varchar(16) | not null | 性别：male/female |
| birth_date | date | not null | 出生日期 |
| bed_no | varchar(32) |  | 床号 |
| is_managed | boolean | default false | 是否在管 |
| managed_at | timestamptz |  | 最近纳管时间 |

#### `glucose_records`
| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| id | bigserial | PK | 主键 |
| hospital_id | uuid | not null | 医院 ID |
| ward_id | uuid | not null | 病区 ID |
| patient_id | uuid | not null | 患者 ID |
| meal_phase | varchar(32) |  | 检测场景（如 餐前） |
| glucose_value | numeric(5,2) | not null | 血糖值 |
| measured_at | timestamptz | not null | 检测时间 |
| is_abnormal | boolean | not null | 是否异常 |

#### `warning_events`
| 字段 | 类型 | 约束 | 说明 |
| --- | --- | --- | --- |
| id | bigserial | PK | 主键 |
| hospital_id | uuid | not null | 医院 ID |
| ward_id | uuid | not null | 病区 ID |
| patient_id | uuid | not null | 患者 ID |
| warning_type | varchar(32) | not null | 预警类型 |
| severity | varchar(16) | not null | 严重程度 |
| abnormal_desc | varchar(128) |  | 异常描述 |
| is_managed | boolean | default false | 是否已纳管处理 |
| warning_at | timestamptz | not null | 预警时间 |

### 2.3 索引建议
- `idx_wards_hospital`：`(hospital_id)`
- `idx_patients_hospital_ward_managed`：`(hospital_id, ward_id, is_managed)`
- `idx_glucose_records_hospital_date`：`(hospital_id, measured_at)`
- `idx_glucose_records_ward_date_abnormal`：`(ward_id, measured_at, is_abnormal)`
- `idx_warning_events_hospital_date`：`(hospital_id, warning_at)`
- `idx_warning_events_ward_date`：`(ward_id, warning_at)`

---

## 3. 接口详细定义

### 3.1 获取在管概览统计
- **Method**: `GET`
- **Path**: `/api/v1/data-analysis/overview`

#### 请求参数（Query）
| 参数名 | 类型 | 必填 | 校验/默认值 | 说明 |
| --- | --- | --- | --- | --- |
| hospitalId | string | 是 | `required,uuid` | 医院 ID |
| statDate | string | 否 | `omitempty,datetime=2006-01-02`，默认当天 | 统计日期 |

#### 响应参数
| 参数名 | 类型 | 说明 |
| --- | --- | --- |
| data.totalWardCount | integer | 总病区数 |
| data.totalManagedPatientCount | integer | 总在管人数 |
| data.todayManagedPatientCount | integer | 今日在管人数 |
| data.todayManagedWardCount | integer | 今日在管病区数 |

#### 成功响应示例
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "totalWardCount": 36,
    "totalManagedPatientCount": 528,
    "todayManagedPatientCount": 43,
    "todayManagedWardCount": 19
  },
  "traceId": "6c66fc7485924f6fb3f6eec31f1ab8f7"
}
```

---

### 3.2 获取病人信息分类统计
- **Method**: `GET`
- **Path**: `/api/v1/data-analysis/patient-structure`

#### 请求参数（Query）
| 参数名 | 类型 | 必填 | 校验/默认值 | 说明 |
| --- | --- | --- | --- | --- |
| hospitalId | string | 是 | `required,uuid` | 医院 ID |
| startDate | string | 否 | `omitempty,datetime=2006-01-02` | 开始日期 |
| endDate | string | 否 | `omitempty,datetime=2006-01-02` | 结束日期 |

> `startDate` 和 `endDate` 建议成对传入；都不传时按当天统计。

#### 响应参数
| 参数名 | 类型 | 说明 |
| --- | --- | --- |
| data.genderDistribution | array<object> | 性别分布 |
| data.genderDistribution[].name | string | 性别名称（男/女） |
| data.genderDistribution[].count | integer | 人数 |
| data.genderDistribution[].ratio | number | 占比（百分比） |
| data.ageDistribution | array<object> | 年龄分布 |
| data.ageDistribution[].range | string | 年龄区间（如 18以下、18-25） |
| data.ageDistribution[].count | integer | 人数 |
| data.ageDistribution[].ratio | number | 占比（百分比） |

#### 成功响应示例
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "genderDistribution": [
      { "name": "男", "count": 281, "ratio": 53.22 },
      { "name": "女", "count": 247, "ratio": 46.78 }
    ],
    "ageDistribution": [
      { "range": "18以下", "count": 6, "ratio": 1.14 },
      { "range": "18-25", "count": 22, "ratio": 4.17 },
      { "range": "26-35", "count": 79, "ratio": 14.96 },
      { "range": "36-45", "count": 133, "ratio": 25.19 },
      { "range": "46-60", "count": 201, "ratio": 38.07 },
      { "range": "60以上", "count": 87, "ratio": 16.48 }
    ]
  },
  "traceId": "96cb78a9f3f54f4f95f633f7dca95f1c"
}
```

---

### 3.3 获取今日病区预警信息排行
- **Method**: `GET`
- **Path**: `/api/v1/data-analysis/ward-warning-rank`

#### 请求参数（Query）
| 参数名 | 类型 | 必填 | 校验/默认值 | 说明 |
| --- | --- | --- | --- | --- |
| hospitalId | string | 是 | `required,uuid` | 医院 ID |
| statDate | string | 否 | `omitempty,datetime=2006-01-02`，默认当天 | 统计日期 |
| limit | integer | 否 | `omitempty,min=1,max=100`，默认 `10` | 返回条数 |

#### 响应参数
| 参数名 | 类型 | 说明 |
| --- | --- | --- |
| data.rankList | array<object> | 病区预警排行 |
| data.rankList[].wardId | string | 病区 ID |
| data.rankList[].wardName | string | 病区名称 |
| data.rankList[].warningCount | integer | 预警人数 |
| data.rankList[].rankNo | integer | 排名 |

#### 成功响应示例
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "rankList": [
      { "wardId": "4ef8f7f8-ff57-4f2e-88d5-a03f90a1981e", "wardName": "内分泌一区", "warningCount": 25, "rankNo": 1 },
      { "wardId": "84f0ebf5-eec8-4e6a-9d4f-e8a29a5df12a", "wardName": "普外二区", "warningCount": 19, "rankNo": 2 }
    ]
  },
  "traceId": "0984d7ad412c4f5d9d9dc98b0576e307"
}
```

---

### 3.4 获取在管病区人数统计列表
- **Method**: `GET`
- **Path**: `/api/v1/data-analysis/managed-ward-list`

#### 请求参数（Query）
| 参数名 | 类型 | 必填 | 校验/默认值 | 说明 |
| --- | --- | --- | --- | --- |
| hospitalId | string | 是 | `required,uuid` | 医院 ID |
| statDate | string | 否 | `omitempty,datetime=2006-01-02`，默认当天 | 统计日期 |
| keyword | string | 否 | `omitempty,max=64` | 病区名称关键字 |
| pageNo | integer | 否 | `omitempty,min=1`，默认 `1` | 页码 |
| pageSize | integer | 否 | `omitempty,min=1,max=100`，默认 `20` | 每页条数 |

#### 响应参数
| 参数名 | 类型 | 说明 |
| --- | --- | --- |
| data.total | integer | 总记录数 |
| data.pageNo | integer | 当前页码 |
| data.pageSize | integer | 每页条数 |
| data.records | array<object> | 病区列表 |
| data.records[].wardId | string | 病区 ID |
| data.records[].wardName | string | 病区名称 |
| data.records[].managedPatientCount | integer | 在管人数 |

#### 成功响应示例
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total": 36,
    "pageNo": 1,
    "pageSize": 20,
    "records": [
      { "wardId": "4ef8f7f8-ff57-4f2e-88d5-a03f90a1981e", "wardName": "内分泌一区", "managedPatientCount": 63 },
      { "wardId": "84f0ebf5-eec8-4e6a-9d4f-e8a29a5df12a", "wardName": "普外二区", "managedPatientCount": 52 }
    ]
  },
  "traceId": "bc41390efbb14004bc8ec7a7304ea1b3"
}
```

---

### 3.5 获取血糖分析占比
- **Method**: `GET`
- **Path**: `/api/v1/data-analysis/glucose-analysis`

#### 请求参数（Query）
| 参数名 | 类型 | 必填 | 校验/默认值 | 说明 |
| --- | --- | --- | --- | --- |
| hospitalId | string | 是 | `required,uuid` | 医院 ID |
| statDate | string | 否 | `omitempty,datetime=2006-01-02`，默认当天 | 统计日期 |
| scope | string | 是 | `required,oneof=managed hospital` | 分析范围 |

#### 响应参数
| 参数名 | 类型 | 说明 |
| --- | --- | --- |
| data.scope | string | 分析范围 |
| data.summary | array<object> | 血糖构成 |
| data.summary[].type | string | 类型：`high`、`normal`、`low` |
| data.summary[].label | string | 展示文案 |
| data.summary[].count | integer | 数量 |
| data.summary[].ratio | number | 占比（百分比） |

#### 成功响应示例
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "scope": "managed",
    "summary": [
      { "type": "high", "label": "高血糖次数", "count": 133, "ratio": 31.82 },
      { "type": "normal", "label": "正常血糖次数", "count": 231, "ratio": 55.26 },
      { "type": "low", "label": "低血糖次数", "count": 54, "ratio": 12.92 }
    ]
  },
  "traceId": "7a2f3f89f7784dfa9f5d5fb03a88d7ec"
}
```

---

### 3.6 获取今日病区血糖异常排行
- **Method**: `GET`
- **Path**: `/api/v1/data-analysis/ward-abnormal-rank`

#### 请求参数（Query）
| 参数名 | 类型 | 必填 | 校验/默认值 | 说明 |
| --- | --- | --- | --- | --- |
| hospitalId | string | 是 | `required,uuid` | 医院 ID |
| statDate | string | 否 | `omitempty,datetime=2006-01-02`，默认当天 | 统计日期 |
| limit | integer | 否 | `omitempty,min=1,max=100`，默认 `10` | 返回条数 |

#### 响应参数
| 参数名 | 类型 | 说明 |
| --- | --- | --- |
| data.rankList | array<object> | 病区血糖异常排行 |
| data.rankList[].wardId | string | 病区 ID |
| data.rankList[].wardName | string | 病区名称 |
| data.rankList[].abnormalCount | integer | 异常人数 |
| data.rankList[].rankNo | integer | 排名 |

#### 成功响应示例
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "rankList": [
      { "wardId": "4ef8f7f8-ff57-4f2e-88d5-a03f90a1981e", "wardName": "内分泌一区", "abnormalCount": 21, "rankNo": 1 },
      { "wardId": "84f0ebf5-eec8-4e6a-9d4f-e8a29a5df12a", "wardName": "普外二区", "abnormalCount": 17, "rankNo": 2 }
    ]
  },
  "traceId": "5129c69ae5aa43f5ba9be866b6d03303"
}
```

---

### 3.7 获取底部异常患者面板数据
- **Method**: `GET`
- **Path**: `/api/v1/data-analysis/abnormal-patient-panels`

#### 请求参数（Query）
| 参数名 | 类型 | 必填 | 校验/默认值 | 说明 |
| --- | --- | --- | --- | --- |
| hospitalId | string | 是 | `required,uuid` | 医院 ID |
| statDate | string | 否 | `omitempty,datetime=2006-01-02`，默认当天 | 统计日期 |
| panelTypes | string | 否 | 多值逗号分隔 | 可选值：`HIGH_24H,TODAY_WARNING,UNMANAGED_WARNING,LOW_24H` |
| pageSize | integer | 否 | `omitempty,min=1,max=50`，默认 `5` | 每个面板返回条数 |

#### 响应参数
| 参数名 | 类型 | 说明 |
| --- | --- | --- |
| data.panels | array<object> | 面板集合 |
| data.panels[].type | string | 面板类型 |
| data.panels[].label | string | 面板名称 |
| data.panels[].total | integer | 对应总人数 |
| data.panels[].records | array<object> | 患者列表 |
| data.panels[].records[].patientId | string | 患者 ID |
| data.panels[].records[].patientName | string | 患者姓名 |
| data.panels[].records[].gender | string | 性别 |
| data.panels[].records[].age | integer | 年龄 |
| data.panels[].records[].wardName | string | 病区名称 |
| data.panels[].records[].bedNo | string | 床号 |
| data.panels[].records[].abnormalDesc | string | 异常描述（如 `餐前(15.4)`） |
| data.panels[].records[].severity | string | 严重程度：`severe`、`moderate`、`mild` |

#### 成功响应示例
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "panels": [
      {
        "type": "HIGH_24H",
        "label": "24h高血糖人数",
        "total": 36,
        "records": [
          {
            "patientId": "83dbb6d5-a40d-4565-97a2-20639ab9a6de",
            "patientName": "张三",
            "gender": "男",
            "age": 58,
            "wardName": "内分泌一区",
            "bedNo": "12A",
            "abnormalDesc": "餐前(15.4)",
            "severity": "severe"
          }
        ]
      }
    ]
  },
  "traceId": "2b03af6474314f6ca27b1bec8e58a438"
}
```

---

## 4. 字典值定义

### 4.1 `panelTypes`
| 值 | 说明 |
| --- | --- |
| HIGH_24H | 24h 高血糖人数 |
| TODAY_WARNING | 今日血糖预警人数 |
| UNMANAGED_WARNING | 血糖预警超标未管人数 |
| LOW_24H | 24h 低血糖人数 |

### 4.2 `scope`
| 值 | 说明 |
| --- | --- |
| managed | 在管血糖分析 |
| hospital | 全院血糖分析 |

### 4.3 `severity`
| 值 | 说明 |
| --- | --- |
| severe | 严重 |
| moderate | 中度 |
| mild | 轻度 |

---

## 5. Gin 路由注册示例

```go
func RegisterDataAnalysisRoutes(r *gin.Engine, h *DataAnalysisHandler) {
	group := r.Group("/api/v1/data-analysis")
	{
		group.GET("/overview", h.GetOverview)
		group.GET("/patient-structure", h.GetPatientStructure)
		group.GET("/ward-warning-rank", h.GetWardWarningRank)
		group.GET("/managed-ward-list", h.GetManagedWardList)
		group.GET("/glucose-analysis", h.GetGlucoseAnalysis)
		group.GET("/ward-abnormal-rank", h.GetWardAbnormalRank)
		group.GET("/abnormal-patient-panels", h.GetAbnormalPatientPanels)
	}
}
```

## 6. GORM 查询实现要点
- 统一使用 `context.Context` + `db.WithContext(ctx)`。
- 排行接口建议使用 PostgreSQL 窗口函数 `ROW_NUMBER()` 生成 `rankNo`。
- 占比字段 `ratio` 建议在 SQL 层或服务层保留 2 位小数（四舍五入）。
- 关键词搜索使用 `ILIKE`（如 `ward_name ILIKE '%keyword%'`）。
- 建议把“高/低/正常血糖阈值”做成可配置项，避免硬编码。
