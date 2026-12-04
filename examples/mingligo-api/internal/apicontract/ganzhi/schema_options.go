// Package ganzhi owns the shared ganzhi wire schema constraints for the HTTP contract.
package ganzhi

import (
	"github.com/google/jsonschema-go/jsonschema"
	schema "github.com/ml8s/mingligo/examples/mingligo-api/internal/apicontract/shared"
	"github.com/ml8s/mingligo/pkg/ganzhi"
)

// Add registers the ganzhi constraints shared by natal domains.
func Add(options *jsonschema.ForOptions) {
	schema.Add[ganzhi.Gan](options, &jsonschema.Schema{
		Types: []string{"null", "string"},
		Enum:  []any{nil, "甲", "乙", "丙", "丁", "戊", "己", "庚", "辛", "壬", "癸"},
	})
	schema.Add[ganzhi.Zhi](options, schema.Enum(
		"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥",
	))
	schema.Add[ganzhi.Wuxing](options, schema.Enum("木", "火", "土", "金", "水"))
	schema.Add[ganzhi.WangShuai](options, schema.Enum("旺", "相", "休", "囚", "死"))
	schema.Add[ganzhi.ShiShen](options, schema.Enum(
		"比肩", "劫财", "食神", "伤官", "偏财", "正财", "七杀", "正官", "偏印", "正印",
	))
}
