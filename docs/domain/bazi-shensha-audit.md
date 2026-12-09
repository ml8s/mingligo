# 八字神煞证据审计

本表是 `pkg/bazi/data/shensha_provenance.json` 的审计索引，不是第二条规则表。
运行时只读取 JSON；这里只记录文献状态、投影范围和待治理项。

## 已入生产证据合同

| Rule ID | 结论 | 口径 | 文献 |
|---|---|---|---|
| `bazi.shensha.natal.triad.taohua` | 咸池/桃花 | classic_core | 《三命通会》卷二·论咸池第三十六 |
| `bazi.shensha.natal.triad.yima` | 驿马 | classic_core | 《三命通会》卷三·论驿马第四十二 |
| `bazi.shensha.natal.triad.huagai` | 华盖 | classic_core | 《三命通会》卷二·论将星华盖 |
| `bazi.shensha.natal.triad.jiangxing` | 将星 | classic_core | 《三命通会》卷二·论将星华盖 |
| `bazi.shensha.natal.triad.jiesha` | 劫煞 | classic_core | 《三命通会》卷三·论劫煞亡神 |
| `bazi.shensha.natal.branch.wang_shen` | 亡神 | classic_core | 《三命通会》卷三·论劫煞亡神 |
| `bazi.shensha.natal.triad.zaisha` | 灾煞 | classic_core | 《三命通会》卷三·论灾煞 |
| `bazi.shensha.natal.nayin.xuetang` | 学堂 | classic_projection | 《三命通会》卷三·论学堂词馆 |
| `bazi.shensha.natal.stem.tian_chu` | 天厨贵人 | classic_projection | 《三车一览》卷五·论天厨禄贵 |
| `bazi.shensha.natal.branch.hong_luan` | 红鸾 | classic_projection | 《果老星宗》神煞总论·驾后神煞歌 |
| `bazi.shensha.natal.branch.tian_xi` | 天喜 | classic_projection | 《果老星宗》神煞总论·驾后神煞歌 |
| `bazi.shensha.natal.day.shi_e_da_bai` | 十恶大败 | classic_core | 《三命通会》卷三·论十恶大败 |
| `bazi.shensha.natal.stem.fei_ren.yang` | 阳干飞刃 | classic_projection | 《三命通会》卷三·论羊刃 |
| `bazi.shensha.natal.stem.tian_yi` | 天乙贵人 | classic_projection | 《三命通会》卷三·论天乙贵人第四十四 |
| `bazi.shensha.natal.stem.tai_ji` | 太极贵人 | classic_core | 《三命通会》卷三·论太极贵第四十七 |
| `bazi.shensha.natal.month.de_xiu` | 德秀贵人 | classic_projection | 《三命通会》卷三·论德秀第五十 |
| `bazi.shensha.natal.stem.jin_yu` | 金舆 | classic_projection | 《三命通会》卷三·论金舆第四十一 |
| `bazi.shensha.natal.stem.yang_ren` | 阳干羊刃 | classic_core | 《三命通会》卷三·论羊刃第五十二 |
| `bazi.shensha.natal.month.tian_de` | 天德 | classic_projection | 《三命通会》卷三·论天月德第四十六 |
| `bazi.shensha.natal.month.tian_de_he` | 天德合 | classic_projection | 《三命通会》卷三·论天月德第四十六 |
| `bazi.shensha.natal.month.yue_de` | 月德 | classic_core | 《三命通会》卷三·论天月德第四十六 |
| `bazi.shensha.natal.month.yue_de_he` | 月德合 | classic_projection | 《三命通会》卷三·论天月德第四十六 |
| `bazi.shensha.natal.month.yue_en` | 月恩 | classic_projection | 《钦定协纪辨方书》卷五·义例三·月恩 |
| `bazi.shensha.natal.stem.lu_shen` | 禄神 | classic_core | 《三命通会》卷三·论十干禄 |
| `bazi.shensha.natal.stem.fei_ren.yin` | 阴干飞刃 | classic_projection | 《三命通会》卷三·论羊刃第五十二 |
| `bazi.shensha.natal.stem.wen_chang` | 文昌 | classic_projection | 《命理探源》论文昌·引《紫微斗数》诀 |
| `bazi.shensha.natal.stem.guo_yin` | 国印 | product_projection | MingliGo 外部排盘兼容契约 |
| `bazi.shensha.natal.stem.fu_xing` | 福星贵人 | modern_projection | 《四柱预测学》福星贵人 |
| `bazi.shensha.natal.day.yin_cha_yang_cuo` | 阴差阳错 | classic_core | 《三命通会》卷三·论阴阳差错煞 |
| `bazi.shensha.natal.stem.xue_ren` | 血刃 | classic_projection | 《五行精纪》卷二十四引《林开五命》 |
| `bazi.shensha.natal.day.tian_she` | 天赦 | classic_core | 《三命通会》卷三·天赦日 |
| `bazi.shensha.natal.day.si_fei` | 四废 | classic_core | 《五行精纪》卷二十三·释凶神例 |
| `bazi.shensha.natal.nayin.ci_guan` | 词馆 | classic_projection | 《三命通会》卷三·论学堂词馆 |
| `bazi.shensha.natal.branch.gu_chen` | 孤辰 | classic_projection | 《三命通会》卷三·论孤辰寡宿第五十九 |
| `bazi.shensha.natal.branch.gua_su` | 寡宿 | classic_projection | 《三命通会》卷三·论孤辰寡宿第五十九 |
| `bazi.shensha.natal.branch.gou_shen` | 勾神 | classic_projection | 《三命通会》卷三·论勾绞第五十八 |
| `bazi.shensha.natal.branch.jiao_shen` | 绞神 | classic_projection | 《三命通会》卷三·论勾绞第五十八 |
| `bazi.shensha.natal.branch.tian_luo` | 天罗 | classic_projection | 《三命通会》卷三·论天罗地网第六十 |
| `bazi.shensha.natal.branch.di_wang` | 地网 | classic_projection | 《三命通会》卷三·论天罗地网第六十 |
| `bazi.shensha.natal.branch.yuan_chen` | 元辰 | classic_projection | 《三命通会》卷三·论元辰第五十四 |
| `bazi.shensha.natal.day.tong_zi` | 童子煞 | product_projection | MingliGo 外部排盘兼容契约 |

`classic_projection`、`modern_projection` 与 `product_projection` 的范围已写进对应实现注释：

- 天乙：卷内汇录《三车一览》《广录》诸说，再投影为日干/年干双查。
- 学堂：原文以年命纳音长生示例，实现为四柱存在性检查。
- 天厨：原文要求食神与禄全见，实现保留该前置条件。
- 红鸾/天喜：星宗驾后神煞借用于年支，实现只作四柱支存在性投影。
- 阳干飞刃：由“羊刃常居禄前一辰”投影为对冲位。
- 德秀：表格可直读，但原文吉断带“无破冲克压”条件；当前只输出存在事实。
- 金舆：原文以禄前二辰立义，实现采用日干参照。
- 天德：原文以十二佐宫立义，实现为月支查目标后在四柱干支上的存在性投影。
- 天德合：原文给出干合与八卦宫合例；干型走天干五合，八卦宫先投影为现行月德表的支型天德，再走支六合。
- 月德：三合月德表可直读原文。
- 月德合：原文按月德干举例；实现由同一张月德表取干后做天干五合。
- 月恩：《钦定协纪辨方书》历例为月建所生之干；现行十二支表与原文一致。原籍是择日/历法口径，八字实现为月令生干的存在性投影，福佑断语不作为已完成判断。
- 禄神：原文逐干直表；实现映射为十干临官位。
- 阴干飞刃：原文以十干正位和“禄前一辰为羊刃，对冲为飞刃”给出通用口径；实现为阴干飞刃表。卷内《子平》“五阴干无刃”是另一口径，已按阳刃/飞刃分规则披露，不混并。
- 文昌：《命理探源》转录题为《紫微斗数》的口诀，再解释为八字“以日主为主”的用法。实现采用这一解释层并投影到四柱支；不是现代紫微斗数命盘规则，也与《三命通会》所列另一文昌贵表不混表。
- 国印：现行逐干表按日干参照与固定偏移做存在性投影。古籍“禄前九位”属星命体系且以年干为主，与现行日干表不同口径；因此不得标为 `classic_projection`，合同降级为 `product_projection`，掌印取象不作为已完成吉凶判断。
- 福星贵人：采用《四柱预测学》逐干查法；实现按日干参照，原文还允许年干参照，因此标为 `modern_projection`。《渊海子平》《三命通会》另有异口径，不与现行表混并，福断语不作为已完成吉凶判断。
- 阴差阳错：《三命通会》原作“阴阳差错煞”，十二日柱可直读原文；生产名保留通称“阴差阳错”。原文男女断语带性别条件，当前只输出日柱存在事实，不展开婚姻判断。
- 血刃：《五行精纪》卷二十四引《林开五命》明确“血刃者禄前一辰是也”。实现按日干取十干禄前一辰，再在四柱地支上做存在性投影；不采用《星学大成》的星盘年起的“定血刃”，血光外伤断语不作为已完成吉凶判断。
- 天赦：四季日柱可直读《三命通会》；原文吉断另带月德秀合空及四大吉时条件，当前只输出季节与日柱匹配的存在事实。
- 四废：八组正四废日可直读《五行精纪》；实现按命理口径收敛到日柱判定，不再泛化到年、月、时，凶断只披露存在事实。
- 词馆：原文以“临官乃词馆之正位”立义；实现按年命纳音同气干支落临官位，文才断语只披露存在事实。
- 孤辰/寡宿：原文以三会方三位进退一辰立义；实现按年支三会组取目标后在四柱支上做存在性投影，孤寡断语不作为已完成判断。
- 勾/绞：原文按阳男阴女、阴男阳女互换前后三辰；实现按年干阴阳、性别与年支偏移投影到四柱支，断语只披露存在事实。
- 天罗/地网：原文界定戌亥为天罗、辰巳为地网；实现沿用通行纳音过滤投影为年命火见戌亥、水土见辰巳，四柱存在性命中，凶断只披露存在事实。
- 元辰：原文以年支对冲后按阳男阴女/阴男阳女取前、后一位；实现按冲位与性别偏移投影到四柱支，凶断只披露存在事实。
- 童子煞：未取得可核对的权威书名、篇名与原文，因此不标 `classic_*` 或 `modern_*`；现行流传表显式降级为 `product_projection`，只作外部排盘兼容存在事实。

## 流运证据合同

流年、流月、流日不再复用 natal Rule ID。同一查表在运行层级做独立投影时，
也建立独立 Rule ID；古籍引文按 ID 独立落合同，便于 loader 做精确消费校验。

| Scope | Rule ID 组 | 命理依据 |
|---|---|---|
| 流年 | `bazi.shensha.flow.annual.triad.taohua` / `yima` / `huagai` / `jiesha` / `zaisha` | 《三命通会》对应桃花、驿马、将星华盖、劫煞亡神、灾煞各篇 |
| 流年 | `bazi.shensha.flow.annual.branch.hong_luan` / `tian_xi` | 《果老星宗》神煞总论·驾后神煞歌 |
| 流年 | `bazi.shensha.flow.annual.stem.tian_yi` | 《三命通会》卷三·论天乙贵人第四十四 |
| 流年 | `bazi.shensha.flow.annual.stem.yang_ren` | 《三命通会》卷三·论羊刃第五十二 |
| 流年 | `bazi.shensha.flow.annual.branch.bing_fu` | 《钦定协纪辨方书》卷三·义例一·病符 |
| 流年 | `bazi.shensha.flow.annual.branch.sang_men` | 《钦定协纪辨方书》卷三·义例一·丧门 |
| 流年 | `bazi.shensha.flow.annual.branch.diao_ke` | 《钦定协纪辨方书》卷三·义例一·吊客 |
| 流年 | `bazi.shensha.flow.annual.branch.da_hao` | 《钦定协纪辨方书》卷三·义例一·岁破·大耗 |
| 流月 | `bazi.shensha.flow.month.triad.taohua` / `yima` / `huagai` / `jiesha` / `zaisha` | 同流年三合神煞各篇；按流月支重新命中 |
| 流月 | `bazi.shensha.flow.month.branch.hong_luan` / `tian_xi` | 同红鸾/天喜依据；按流月支重新命中 |
| 流月 | `bazi.shensha.flow.month.stem.tian_yi` | 同天乙依据；按流月支重新命中 |
| 流月 | `bazi.shensha.flow.month.stem.yang_ren` | 同羊刃依据；按流月支重新命中 |
| 流日 | `bazi.shensha.flow.daily.stem.tian_yi` | 《三命通会》卷三·论天乙贵人第四十四 |
| 流日 | `bazi.shensha.flow.daily.stem.wen_chang` | 《命理探源》论文昌·引《紫微斗数》诀 |
| 流日 | `bazi.shensha.flow.daily.triad.yima` / `taohua` / `huagai` | 《三命通会》对应驿马、咸池、将星华盖各篇 |

流运描述只披露“流运支/干命中”的事实；吉凶和趋避断语不作为已完成判断。

## 命理事实 / 取象断语边界

八字神煞的 `description` 现在统一落在事实边界：先说明命中结构（如“三合中位命中”“日干刃位
命中”），再用“取象不作已完成判断”声明解释范围。所有 `主……` 形式的未限定吉凶断语已移出
MingliGo；counsel 只能把这些取象作为候选取象，不得当作引擎给出的终局结论。

`TestShenShaDescriptionsStayAtFactBoundary` 会扫描 golden 盘的每条神煞，拒绝未携带
`rule_id` / `basis` 的命中，也拒绝以“主……”或“，主……”承载未限定断语的 description。

流年值年神煞的 projection 范围：

- 病符：原文为择岁方位神煞，定义“常居岁后一辰”；实现投影为流年支后一位与四柱支的存在性命中，病灾断语不作为已完成判断。
- 丧门：原文为择岁方位神煞，定义“常居岁前二辰”；实现投影为流年支前二位与四柱支的存在性命中，死丧断语不作为已完成判断。
- 吊客：原文为择岁方位神煞，定义“常居岁后二辰”；实现投影为流年支后二位与四柱支的存在性命中，哀泣断语不作为已完成判断。
- 大耗：原文与岁破同位，定义“太岁所冲之辰”并有破散虚耗之义；实现投影为流年支对冲位与四柱支的存在性命中，破财断语不作为已完成判断。

## 跨体系来源审计

跨体系依据不是禁止项，但必须同时满足三条：

1. `basis_kind` 只能是投影层（`classic_projection` / `modern_projection`）或显式 `product_projection`，不得标成本体系 `classic_core`。
2. 出处、章节和引文必须暴露原始体系；不得把其他体系的书名、宫位、方位或断语改写成八字原生依据。
3. 实现注释与本文档必须写清投影边界，吉凶断语不因借用自动升级为已完成判断。

当前已审到的跨体系项分类如下：

| 原始体系 | Rule ID | 处理 |
|---|---|---|
| 星命/驾后神煞 | 红鸾、天喜的 natal / 流年 / 流月规则 | 《果老星宗》为星命驾后神煞；按年支/流支取目标后只做四柱支存在性投影，不使用紫微宫位或星盘行限。 |
| 择日/历法（月神） | `bazi.shensha.natal.month.yue_en` | 《钦定协纪辨方书》月恩吉日为“阳建所生之干”；八字仅投影月支生干的存在性事实。 |
| 择日/历法（岁神） | 病符、丧门、吊客、大耗的流年规则 | 《钦定协纪辨方书》为岁神/方位依据；按流年支偏移投影到四柱支，不把择日宜忌并入八字断语。 |
| 古籍转引 | natal 与流日文昌 | 《命理探源》转录题为《紫微斗数》的口诀，再解释为“以日主为主”的八字用法；按投影层收录，不混现代紫微命盘。 |

全量 `shensha_provenance.json` 扫描后，未再发现其他 `classic_core` 条目引用非八字体系来源。
血刃已从《星学大成》体系改回《五行精纪》引《林开五命》的八字口径；小运中的《星平会海》属该书
“起八字例·时起小运”的八字小运章节，按独立学派表收录，不属于跨体系混表。

## 下一批强证据候选

1. 禄系扩展：原文中的生成禄、真禄、食神带禄等尚未实现；不得混入当前禄神存在性命中。

## 必须裁决后才可入证据合同

| 规则 | 问题 |
|---|---|

## 未证据化 legacy 债务

已清零。生产 `ShenShaProjection` 的全部命中均携带 `rule_id` 与 `basis`；
无文献支撑的兼容规则只作显式产品口径披露，不伪装为古籍证据。
