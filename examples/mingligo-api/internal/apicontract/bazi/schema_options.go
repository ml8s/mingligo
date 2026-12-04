package bazi

import (
	"github.com/google/jsonschema-go/jsonschema"
	ganzhicontract "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/ganzhi"
	schema "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/bazi"
)

// SchemaOptions returns all constraints used by Bazi wire contracts and views.
func Add(options *jsonschema.ForOptions) {
	ganzhicontract.Add(options)
	schema.Add[bazi.LiuNianShenShaName](options, schema.Enum(
		"亡神", "元辰", "劫煞", "勾神", "十恶大败", "华盖", "四废", "国印", "地网",
		"天乙贵人", "天厨贵人", "天喜", "天德", "天德合", "天罗", "天赦", "太极贵人",
		"孤辰", "寡宿", "将星", "德秀贵人", "文昌", "月德", "月恩", "桃花", "灾煞",
		"禄神", "福星贵人", "童子煞", "红鸾", "绞神", "羊刃", "血刃", "金舆",
		"阴差阳错", "飞刃", "驿马", "病符", "丧门", "吊客", "大耗",
	))
	schema.Add[bazi.NatalRelationKind](options, schema.Enum(
		"zhi_liu_he", "liu_chong", "liu_hai", "liu_po", "an_he", "liu_xing",
		"gan_he", "gan_he_candidate", "gan_chong", "gan_chong_candidate",
		"san_he", "san_he_partial", "san_hui",
	))
	schema.Add[bazi.PillarIndex](options, schema.Enum("nian", "yue", "ri", "shi"))
}

// SchemaOptions returns all constraints used by Bazi wire contracts and views.
func SchemaOptions() *jsonschema.ForOptions {
	options := schema.SchemaOptions()
	Add(options)
	return options
}
