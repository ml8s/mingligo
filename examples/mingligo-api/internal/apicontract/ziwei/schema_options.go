package ziwei

import (
	"github.com/google/jsonschema-go/jsonschema"
	ganzhicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/ganzhi"
	schema "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/ziwei"
)

// SchemaOptions returns all constraints used by Ziwei wire contracts and views.
func Add(options *jsonschema.ForOptions) {
	ganzhicontract.Add(options)
	schema.Add[ziwei.SiHua](options, schema.Enum("禄", "权", "科", "忌"))
	schema.Add[ziwei.Brightness](options, schema.Enum("庙", "旺", "得", "利", "平", "陷", "不"))
	schema.Add[ziwei.GongIndex](options, schema.Enum(
		"命宫", "兄弟", "夫妻", "子女", "财帛", "疾厄", "迁移", "仆役", "官禄",
		"田宅", "福德", "父母",
	))
	schema.Add[ziwei.JuShu](options, schema.Enum("water_2", "wood_3", "metal_4", "earth_5", "fire_6"))
	schema.Add[ziwei.ShenSha](options, schema.Enum(
		"华盖", "咸池", "孤辰", "寡宿", "破碎", "蜚廉", "龙池", "凤阁", "天哭",
		"天虚", "天空", "天德", "月德", "天姚", "天刑", "阴煞", "解神", "天月",
		"天巫", "台辅", "封诰", "天厨", "天官", "天福", "截路", "空亡", "红鸾",
		"天喜", "三台", "八座", "恩光", "天贵", "旬空", "年解", "天才", "天寿",
		"天伤", "天使",
	))
	schema.Add[ziwei.StarIndex](options, schema.Enum(
		"紫微", "天机", "太阳", "武曲", "天同", "廉贞", "天府", "太阴", "贪狼",
		"巨门", "天相", "天梁", "七杀", "破军", "禄存", "天魁", "天钺", "左辅",
		"右弼", "文昌", "文曲", "擎羊", "陀罗", "天马", "火星", "铃星", "地空",
		"地劫", "红鸾", "天喜",
	))
}

// SchemaOptions returns all constraints used by Ziwei wire contracts and views.
func SchemaOptions() *jsonschema.ForOptions {
	options := schema.SchemaOptions()
	Add(options)
	return options
}
