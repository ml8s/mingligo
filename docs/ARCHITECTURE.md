# MingliGo 系统架构：命理符号空间与算子

本文是唯一的设计文档，讲清楚内核的构造方式：**一个封闭的命理符号空间，所有运算是在其上运行的纯函数算子，文本只通过双向映射进出。** 错误与 panic 契约见 §6，版本与兼容性承诺见 [`COMPATIBILITY.md`](COMPATIBILITY.md)。

## 1. 核心模型

把命理内核建模成一个代数结构：

```text
外部文本 ──encode──▶ ┌─────────────────────────────┐ ──decode──▶ 外部文本
                     │  符号空间                      │
                     │  算子: 符号ⁿ → 符号ᵐ (纯函数)   │
                     └─────────────────────────────┘
```

- **符号** = 空间里的点（命理概念的封闭集合）
- **算子** = 空间上的函数：输入符号、输出符号，结果仍在空间内（封闭性）
- **encode / decode** = 空间与文本世界之间唯一的接口

三条公理：符号唯一定义、算子纯函数、文本只在边界。

## 2. 符号空间

符号按领域归属定义，底层只定义一次、上层复用。**每个域包都有 `symbols.go`**，集中定义该域所有封闭命理概念（类型 + 常量 + `Encode`/`Decode`）：

| 域包 | 负责的符号 |
|---|---|
| `ganzhi` | 干、支、五行、阴阳、十神、旺衰、性别、刑类型 |
| `tianwen` | 节气、历法日期、时间边界 |
| `luoshu` | 九宫、八卦 `Trigram`（跨派风水/奇门共用） |
| `fengshui` | 三元龙 `YuanLong`（24山体系） |
| `bazi` | 格局、从格、日支取象 `BranchImageKind`、宫位状态 `PalaceState`、神煞名 `ShenShaName`、关系种类 |
| `qimen` | 宫位 `GongIndex`、门 `DoorIndex`、星 `StarIndex`、神 `SpiritIndex`、金函十二神 `JinhanSpirit`、五行关系 `ElementRelation` |
| `liuyao` | 六亲、六神、爻标、格局子类 |
| `ziwei` | 星曜、亮度 `Brightness`/分组 `BrightnessGroup`、主星态 `MajorStarState`、四化、宫位 |
| `bazhai` | 命卦组 `LifeGroup`、卦组 `TrigramGroup`、游星 `YouXing`、吉凶 `Rating`、匹配 `Match` |
| `huangli` | 建除 `JianChu`（十二建除神） |
| `xuankong` | 元 `Yuan`、运名 `YunName`、伏吟/反吟层 `RecitationLayer` |

符号在归属域定义、跨包复用（如 `GongIndex`/`Trigram`/`ganzhi.YinYang`），不重复造。**所有命运算子都在符号空间内计算**——全局扫描确认零中文字符串参与运算；文本只在输出边界 decode 出来（string 底层符号直接输出文本，bool 符号经 MarshalJSON）。

流期核心也遵守同一规则：`LiuNian` / `LiuYue` / `LiuRi` / `LiuShi` / `XiaoYun`
的十神、五行与时辰字段均为 `ganzhi.ShiShen`、`ganzhi.Wuxing`、`ganzhi.Zhi`，
View 才 decode 为文本。大运步骤同样以符号保存十神与五行，避免“计算后转字符串、
输出前再编码”的往返。

## 3. 双向映射（唯一边界）

以**符号系统为中心**定义方向：

```text
encode: 文本 → 符号   （人类语言编码进系统；输入边界）
decode: 符号 → 文本   （系统解码出人类语言；输出边界）
```

- `DecodeXxx` 是查表的权威实现；`MarshalJSON`、`String()` 薄壳都调它，映射逻辑只有一份。
- 数据文件（JSON）加载时就把中文 key/value 经 `EncodeXxx` 转成符号，**不把显示文本当内部 key**。
- 规则表用符号做代理键：`map[StrengthLevel]rule`、`map[ganzhi.Wuxing]...`，改名/国际化不影响内核。

## 4. 算子规范

**所有命理计算算子都是纯函数**——数学函数语义：

- 输入输出严格是符号（或值对象、`int`/`bool` 等数量标志），不出现表示命理概念的裸 `string`。
- 无副作用：不写指针参数指向的数据、不写全局可变状态；确定性。
- 装配阶段用 `with*(x T) T` 值入值出，不用 `apply*(x *T)`。
- 命中集用 `merge*` 纯累积（如 38 个神煞 helper 返回 `[4][]...` 再由 `mergeShenSha` 合并）。
- 数据加载后的规则表只读；节气等 memo 缓存属实现优化豁免。

## 5. 时间与数据

时间是天文事实，不是产品约定。`tianwen` 提供标准时/真太阳时的**投影函数与边界解析**、节气精确时刻与农历投影，以及 `JieQi`/`LunarBasis` 符号（四个时间尺度本身是 `time.Time` + 命名约定，不是 Go 符号类型）；八字等域只消费这些事实。所有需要出生时刻的入口用 `Compute*`（标准时），时间解析先走 `tianwen.ResolveStandard`。

对外只需标准时 + 经度：`Compute*(standard, longitude, ...)` 内部完成真太阳时投影（年/月按标准时定节气，日/时按真太阳时定日界与时辰）。接收已投影 `gt, st` 的双时间原语不导出，仅是内部实现细节——调用方不需要、也不应自行提供真太阳时。例外：`tianwen.ComputeBazi(gt, st)` 是投影函数本身（四柱原子算子），保留导出。

## 6. 错误与 panic 契约

内核是纯函数算子集合，错误只来自输入事实，全部以 `error` 返回，并支持
`errors.Is` 判别。核心哨兵由基础域拥有：

| 哨兵 | 语义 |
|---|---|
| `tianwen.ErrUnsupportedTime` | 瞬时超出保证历法范围 1900–2100 |
| `tianwen.ErrInvalidLongitude` | 经度超出 `[-180,180]` 或非有限值 |
| `tianwen.ErrInvalidDate` | 公历日期不存在（如 2 月 30 日） |
| `ganzhi.ErrUnknownSymbol` | 文本无法解码为封闭干支/五行/性别符号 |

各域在核心哨兵之上补充自己的输入哨兵：
`liuyao.ErrInvalidCasting`、`liuyao.ErrInvalidChart`、
`qimen.ErrUnknownMethod`、`qimen.ErrInvalidYongShen`、
`huangli.ErrInvalidQuery`、`bazi.ErrInvalidCore`、
`ziwei.ErrInvalidCore`、`ziwei.ErrInvalidFlowContext`、
`ziwei.ErrInvalidBondSideFacts`。加载嵌入表失败返回 error（构建期已校验，
运行时不可达）。

- **公共 API 零 panic**：`pkg/*` 全部代码（含导出入口）不调用 `panic`。
- **嵌入数据完整性**：表在加载时校验，损坏即构建缺陷；加载失败以 error
  返回，运行时不可达。当前内核零 panic；`func init()` 是 gate 允许的唯一
  例外位置，以备数据完整性校验的将来需要。
- **机器强制**：`TestFactCoreHasNoPanicCalls` 扫描 `pkg/**.go`（非测试），
  `init` 之外出现 `panic` 即失败。

传输适配器把哨兵映射为协议错误码（如 HTTP 422）；未分类错误按内部错误
fail-closed 处理，绝不静默降级。

## 7. 输出与适配器

- HTTP API 是 MingliGo 的产品适配器，不是内核：内核是领域事实层，传输层只是它的一个消费者。agent-facing MCP 由 Counsel 拥有，不在 MingliGo 内。
- domain 输出**结构化 object**，字段该 string 就 string、该 int 就 int，**不产出 JSON**。
- 每个领域提供 `XxxView`（Go struct，按命理子域聚合 + `json` 字段名 + `jsonschema` 描述惰性元数据）和 `Chart.View()` 方法：把计算形态（Chart）的碎片按领域语义归位到输出契约。View 是唯一的领域输出模型。
- `examples/mingligo-api/internal/apicontract` 拥有 HTTP input/output schema；领域包只拥有原子命理方法与 View。适配器不得 patch、reshape、重命名或重复定义命理事实。
- API contract 层不得手写领域事实 schema：普通 View 从类型反射生成，协议包装、series oneOf 和 runtime invariant 只在 schema 层显式收紧。
- domain 是可独立组合的 Go 库；`mingligo-api` 是官方 HTTP 适配器。agent-facing MCP 属于 Counsel，可作为消费方聚合多个 atomic API capability，但 MingliGo 不为 MCP 保持 aggregate contract。
- contract 只拥有 wire 类型、约束和 schema；不承载 series loop、用例编排或领域计算。泛型执行器不得放在 contract 包，领域序列推进由对应 domain 包提供确定性算子。
- HTTP 等适配器**只透传领域 View**；常规 View schema 从 View 类型反射生成，序列/oneOf 等协议包装由 API contract 层显式定义。适配器**不新增命理事实、不改名领域键**，`MarshalJSON` 只负责边界 decode。
- **View 与 Chart 解耦**：Chart 保持最适计算的形态（可平行数组/内部符号），View 定义稳定的输出契约（可读字段、领域聚合）。填充分次序自由，但同一实体的碎片必须归位到同一对象。
- **API contract 是唯一 wire 约束来源**：符号类型由 domain 拥有，其 wire enum、长度、范围和 oneOf 分支统一登记在 API contract；不得在 adapter 侧再造第二套命理契约。
- **命名规则：标准时主入口 = 对外统一接口 = 裸名**（`ComputeChart` / `ComputeLiuNianSeries`），不带任何锚后缀；变体一律显式后缀——`ForYear`（按年粗锚）、`FromTime`/`FromCore`（已解析锚）、`With*`（带选项）、`Series`（批量）。`At` 后缀已全仓废弃。流层对外导出面只含 series 与 chart/bond 等非序列方法；单项、resolve、next、变体一律非导出。
- **值语义：必选锚参数一律值传递**（`Chart` / `LongitudeRange` / `Yuan` 等值入值出，全仓零就地修改）；可选锚/可选事实用指针编码（nil = 不存在或不适用，如流年超出大运、无宅盘叠加模式、可选互动基准），由入口 nil 守卫消化。
- 注：bond（合婚）、atomic 流盘序列、liuyao_qigua（起卦）能力均已 View 化——合婚用 `bazi.BondView`/`ziwei.BondView`，流盘按流年/月/日/时/小运发布独立 series View，起卦输出用 `liuyao.QiguaView`，六爻 request/output schema 由 `examples/mingligo-api/internal/apicontract/liuyao` 拥有。领域系列/事件对象以显式映射为主，关键命理事实不经 roundtrip；time_now/city_info 是领域边界信息能力，其 wire contract 由 API contract 层拥有。Bazi 合盘的 wire 投影仍暂由 `Bond.View()` 映射，其 JSON roundtrip 清理是下一批 contract 收口。

### 流盘骨架（四层一致性）

八字与紫微的流年/月/日/时四层输出遵循统一骨架，每一层都发布：

- **本层柱事实**：流期干支、十神、神煞/流曜、层界（立春年界/节气月界/干支日界/真太阳时界）
- **日主关系**（八字）：`sheng_ri`/`ke_ri` 与十神，经纯函数 `flowDayMasterFacts` 统一计算，四层口径一致
- **上层交互**：与本命/大运/更高流层的**干支两层**关系（`zhuInteraction` / 紫微四化落宫），经纯函数 `analyzeFlowAgainstRef` / `flowPalaceGan` 统一计算

参照柱由 `resolveFlowRefs` 单一解析（大运/流年复用 `liuRiDayunLiunian` 的立春年权威），避免在每层重复实现时间投影。紫微流宫宫干由五虎遁 `flowPalaceGan` 推出；`liu_ming_zhi` 与 `is_liu_ming` 宫互证。

**已知流派口径差异（不改计算，仅标注）**：紫微流时干支按当日日柱起五鼠遁（随 iztro，晚子时不换日干）；八字 `HourPillar` 则按真太阳时 ≥23:00 取次日日干起时干。二者是紫微与八字两体系各自的传统口径，同仓库并存但**不得混用**——消费者不可把八字流时干支代入紫微四化，反之亦然。

**规则表来源与流派口径声明（深度评审 C6 修订）**：

- 规则来源分层：`strength_rules.json`、`ten_god_strength_rules.json` 和扶抑喜忌表引用《千里命稿》已核对原则，标记 `modern_projection`；根别、印比计数与五行展开等量化投影仍由该表披露。`congge_rules.json` 的数值从格判定为 `product_projection`。loader 按上述合同 fail-closed；运行结果暴露选中的 `rule_basis`。
- 紫微亮度：`miao_wang.json` 采用 iztro 现代七级表（庙/旺/得/利/平/不/陷），不是《紫微斗数全书》原表；至少 6 宫与全书不同。
- 紫微壬干四化：数据用左辅化科（北派口径），《紫微斗数全书》作天府化科。这是派别差异而非计算错误，当前实现固定采用北派。
- 八宅伏位：四吉星之末，等级"小吉"（第四吉星），不是"平"。
- 其他流派选择：十二长生用《三命通会》阳顺阴逆（《滴天髓阐微》主张阴阳同生同死）；无恩/恃势刑用《三命通会》命名（《渊海子平》互换）；纳音"泉中水/井泉水""金箔/金泊"取前者；文昌口诀用坊间版（《三命通会》另有版本）。

**同名字段分属不同子域**：流期干支统一用 `liu_qi.gan`/`liu_qi.zhi`（周期层），流宫干支用 `gong_wei[].gan`/`zhi`（宫位层）——两者同名不同义，以字段名和子域区分，避免消费者混淆。

**View 子域划分（命理域重构定稿）**：

所有 View 子域必须是命理领域概念（四柱/大运/十神/神煞/格局/应期/十二宫等），以命理拼音术语命名（json key snake_case、Go 字段 PascalCase）。工程泛化容器（`analysis`/`facts`/`meta`/`structure`/`conclusions`/`markers`/`special_facts`/`palace_facts`/`event`/`directions`/`taboos` 等）全部拆除或改名，不保留"标注代替拆分"的例外。

- 八字 ChartView：`pillars`/`da_yun`/`yong_shen_qu_fa`（含 `guan_sha_qu_qing`/`cai_ku`）/`guan_xi`（含 `pei_ou_gong`）/`wang_shuai`/`san_yuan`/`chang_sheng`/`shen_sha`；`li_fa`/`fang_fa_kou_jing`（原 `li_fa_kou_jing` 拆分）
- 六爻 ChartView：`analysis` 容器拆除，现为 `ben_gua`/`liu_yao`/`bian_yao`/`ri_chen_yue_jian`/`yong_shen`（唯一用神事实源）/`ge_ju`/`fu_shen`/`shi_qi`/`dong_yao_guan_xi`/`zhi_guan_xi`/`mao_dun_xin_hao`/`gua_ci`/`fang_fa_kou_jing`
- 奇门 ChartView：`pai_pan_fang_fa`/`jiu_gong_pan`/`ke_ying`/`jiu_gong_gu_you`/`jiu_gong_ben_pan`/`gan_luo_gong`/`fu_shi`/`shen_sha`/`ge_ju`/`ying_qi`/`yong_shen`/`zhuan_zhan`（金函玉镜分支同为 `pai_pan_fang_fa`/`jiu_gong_pan`）
- 紫微 ChartView：`li_fa_kou_jing`/`pai_pan_kou_jing`（局数 `ju_shu_ma`/`ju_shu`）/`shi_er_gong`/`kong_gong_san_fang`/`ge_ju`（裸数组）/`da_xian`（裸数组）/`ming_zhu_shen_zhu`
- 黄历：`li_fa`/`ren_yuan`/`ri_zhu`（含 `wuxing`）/`fang_wei_shen_sha`/`peng_zu_bai_ji`/`jian_chu_huang_dao`/`xiu`/`shi_chen`/`yi_ji`；玄空：`yun`/`zuo_shan`/`xiang_shan`/`gong_wei`/`si_da_ju`/`fu_yin_ceng`/`fan_yin_ceng`/`shou_shan_chu_sha`（显式 View 类型）；八宅：`ming_gua`/`si_ji_si_xiong_fang`/`chu_sheng_nian_xing`/`men`/`zhu`/`zao`
- 同型不同坐标系字段用命理名与子域区分：`si_hua[].gong`=本命宫序、`gong_wei[].name`=流盘宫名；`ming_gong` 四层统一由 `flowMingGongIndex` 计算

消费方（counsel）的 Python 路径、Pydantic 契约（extra=forbid）、JSON path contract 全部同步到新命理域，golden/fixture 随领域结构更新。

正确性由分层验证保证：纯函数穷举/oracle → 逐阶段差分不变性基线（原字段逐字节相同，只放行白名单变更）→ 接线 oracle → golden 人工审查 → make gate。

## 8. 事实层与分析层的边界

MingliGo 只做**确定性排盘计算**：领域输出是符号空间上的**命理领域事实**。上层内容服务（counsel）负责**拟合分析**——多因素加权、规则冲突消解、概率性倾向，其规则表用经典依据做拟合包装。二者判据：

| 判据 | 归属 | 例子 |
|---|---|---|
| **直推**（经典明确规定的固定映射，无权衡拟合） | 命理领域事实，留在内核 | 神煞取象「天乙贵人→遇难有救」、奇门克应「庚+丙→白入荧贼即来」、玄空加会「一二同宫→土克水」、建除宜忌 |
| **拟合**（多因素加权、冲突消解、概率倾向） | 分析层，归 counsel | 用神选取、格局成败、综合吉凶判断 |
| **冗余 description**（结构化字段已表达的构成白话） | 删除 | 调候「某月某干用某调候」、紫微格局「太阳居午宫」 |

**直推断语是符号空间的例外：它们无法（也无必要）符号化。** 其 key（神煞名、干组合、星曜组合）已符号化；文本是查表的 **value**，不参与任何运算，只在输出边界作为原生文本 decode 出来。给它编符号 ID 再 decode 回文本没有收益。这与第 3 节一致：断语是 decode 方向的终点，不是空间内的点。

经典原文自带的适用边界声明（如「客主吉凶须合局与用神另断」「断语两说并存」「须核元运与峦头」）是对固定映射的忠实转录，仍属直推事实，不是拟合。

**命理逻辑落表**：客观命理知识（固定取象、属性、取用规则）以数据表承载，**由 MingliGo 权威持有**，不放分析层。例如奇门宫位人物/高低/内外、门星吉凶宜事落 `pkg/qimen/data/gong_facts.json`，以现有符号（GongIndex/DoorIndex/StarIndex）为 key、loader 经 `Encode*` 转符号、输出边界 decode 为文本；方位复用 `luoshu` 共享权威表。分析层（counsel）只读 chart 输出，不再自带镜像表。

**神盘建模：跨派共用符号 + 门派命名 decode + 独立符号集**。转盘/飞盘/鸣法的神是**同一批传统神**（槽位 1-9），仅命名约定不同（阴阳遁异名、飞盘/鸣法固定名）；因此共用一个 `SpiritIndex`，输出**稳定槽位 key**（`shen_symbol`，如 `gouchen`，恒不随门派/阴阳遁变）与**门派显示名**（`shen`，如白虎/勾陈）两个字段，由消费端取用。金函十二神（地钥/六贼/…）是真正不同的神，用独立符号集 `JinhanSpirit`。按门派归属落在数据/命名层（`plate.json` 三张表 + `jinhan.json`），符号层不按门派拆分——否则会把"转盘白虎"和"飞盘白虎"（同一神）误建成不同符号，违反领域事实。

**盘面派生结论由引擎产出**：给定盘结果唯一的派生事实，作为 chart 字段输出，消费端只读不重算。这些字段先符号化（封闭集符号 / string 底层值即文本），算子在符号空间内计算，输出边界 decode 为文本——符合六边形架构。已落地：八字 `guan_xi.pei_ou_gong`（从 guan_xi 关系派生）与 `shen_sha.ri_zhi_xiang`（从日支神煞/墓库派生）；紫微 `liang_du_group`/`zhu_xing_state`（从亮度/主星派生）；奇门 `gong_relations`（九宫五行关系矩阵，由 ganzhi Sheng/Ke 计算）。消费端删除对应的本地命理表与推算（constants 合化表、qimen 生克表等）。**边界**：依赖"盘中未出现的实体"（如未出现的十神的五行）的推算、以及静态知识表本身，仍留消费端——它们不是盘面结论。

## 9. 验证

- 每个工具保留 domain 输出与 wire 的等价测试，`json.Marshal` 输出字节由 golden/schema 守护。
- Wire names for domain entities and facts are registered in
  [`domain-registry.json`](domain-registry.json). A semantic definition has one
  canonical key; aliases are forbidden rather than silently supported.
- 改动符号或算子后跑 `make gate`（gofmt/lint/vet/test/build）。
- 主测试历法范围 1900–2100；范围外不保证历法、时区与符号表兼容。

## 10. 判定标准（审计用）

| 情形 | 判定 |
|---|---|
| 命理概念是封闭集却用裸 `string`/`map[string]` 运算 | 违规，必须符号化（即使当前只喂输出） |
| 算子写指针参数 / 全局可变状态 | 违规，改值入值出 |
| 直推的查表式断语文本（经典固定映射，作为输出 value） | 合规，属命理事实；不符号化 |
| 拟合性分析（多因素加权/概率倾向）混入领域层 | 违规，归内容层 counsel |
| 冗余 description（结构化字段已表达的白话复述） | 删除 |
| `Encode`/`Decode`、数据加载、输出展示文案 | 边界，合规 |
| wire 契约强制的 string-keyed map、复合非封闭值（如 `main_qi_not_transparent`） | 真边界，合规 |

## 附录：审计判定清单（曾争议的项）

| 项 | 判定 | 理由 |
|---|---|---|
| `NatalRelationMember`/`StemOccurrence`/`TargetedRelationEvidence` 的干支 | 已符号化 | 曾被 `EncodeGan/Zhi` 反解参与运算，是符号→string→符号往返 |
| `WuxingState.Wuxing/Season` | 已符号化 | 用解码文本比较旺衰；改符号后直接比较 |
| `rel*` 干支关系、`cat*` 神煞吉凶 | 已符号化 | 封闭命理概念具名化 |
| `CandidateWuxing`/`TenGodSource`/`TripleRelationKind`/`GanZhiRelationKind`/`PatternSubType`/`StarLei` | 已符号化 | 封闭集具名（string 底层，值即文本），即使只喂输出 |
| `FuYiResult.WangShuai`/`WuxingCount` 的 string key | 真边界 | wire 契约强制 string-keyed map；符号 key 会输出数字破坏契约。消费端用 `fuYiWangShuaiAt` 单一边界 helper 转符号 |
| `TombSchool.EarthBranch` | 真边界 | 固定"辰"的流派标注，不参与卦理；在 `fang_fa_kou_jing.mu_ku_liu_pai` 中透传，符号化需拆整个 View |
| `TiaoHouResult.MarshalJSON` | 特例 | all-null secondary 是 domain 的输出形状定义（ADR 0004: domain owns output shape），非符号映射；wire 侧同形状对象 schema 依赖它 |
| `main_qi_not_transparent` 等复合值 | 真边界 | 非封闭集，string 合理 |
| 数据加载 `Encode*`、输入校验 | 边界 | string→符号在入口、符号→文案在出口 |
| 直推查表断语（神煞取象/奇门克应/玄空加会/建除宜忌） | 例外，留内核 | 文本是查表 value 不参与运算，key 已符号化；见第 7 节 |
| 冗余 description（调候口径/紫微格局构成） | 已删除 | 结构化字段已表达同一事实 |
| 六爻用神多现取舍（旺衰>动>不破>不空>不伤>近世应） | 直推，留内核 | 《增删卜易》明文固定优先级，确定性无权衡；候选全量输出供复核。区别于八字用神（多因素权衡，归 counsel） |
