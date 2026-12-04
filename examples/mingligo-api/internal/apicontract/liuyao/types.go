// Package liuyao owns the transport-facing Liuyao contracts for the MingliGo HTTP API. Core pkg/liuyao stays focused on calculation.
package liuyao

import (
	"github.com/ml8s/mingligo/pkg/liuyao"
)

// QiguaMode is the caller-selected source of a new casting.
type QiguaMode string

// QiguaModeAuto, QiguaModeCoins, and QiguaModeYaos select the casting origin.
const (
	QiguaModeAuto  QiguaMode = "auto"
	QiguaModeCoins QiguaMode = "coins"
	QiguaModeYaos  QiguaMode = "yaos"
)

// CoinRound is one raw three-coin outcome in call order.
type CoinRound [3]liuyao.CoinFace

// CoinRounds are exactly six rounds, bottom line first.
type CoinRounds []CoinRound

// YaoValues are exactly six normalized yao values, bottom line first.
type YaoValues []int

// QiguaOrigin is the transport request for creating one casting.
type QiguaOrigin struct {
	Mode   QiguaMode  `json:"fang_shi" jsonschema:"起卦模式：auto 安全随机，coins 传六组铜钱，yaos 传六个爻值。"`
	Rounds CoinRounds `json:"tong_qian_ji_lu,omitempty" jsonschema:"coins 模式：六组三枚铜钱，初爻到上爻。"`
	Yaos   YaoValues  `json:"yao_zhi,omitempty" jsonschema:"yaos 模式：六个爻值，初爻到上爻。"`
}

// Focus is the user-facing focus before domain resolution.
type Focus struct {
	Kind        string `json:"kind" jsonschema:"焦点类型；matter 表示按问事类别推导，qu_yong 表示显式取用类别。"`
	Matter      string `json:"matter,omitempty" jsonschema:"问事类别；relationship 需同时提供 perspective。"`
	Perspective string `json:"perspective,omitempty" jsonschema:"仅 relationship 使用：问卦人性别，male 男占女，female 女占男。"`
	QuYong      string `json:"qu_yong,omitempty" jsonschema:"高级显式取用类别。"`
}

// QiguaContext freezes time, location, and resolved focus context.
type QiguaContext struct {
	StandardTime string  `json:"shi_jian" jsonschema:"起卦地标准时间（无 DST），RFC3339 带 offset。"`
	Longitude    float64 `json:"jing_du" jsonschema:"起卦地经度（-180..180）；真太阳时校正用于时辰。"`
	Focus        Focus   `json:"focus" jsonschema:"占问焦点；起卦时确定性解析为用神。"`
}

// QiguaInput creates one immutable casting event.
type QiguaInput struct {
	Origin         QiguaOrigin  `json:"origin" jsonschema:"起卦创建方式；只用于创建一次卦象事件。"`
	CastingContext QiguaContext `json:"qi_gua_qing_jing" jsonschema:"起卦地标准时间、经度与用户确认的占问焦点。"`
}

// ChartInput consumes the immutable event returned by qigua.
type ChartInput struct {
	Event *liuyao.QiguaEventView `json:"qi_gua" jsonschema:"liuyao_qigua 返回的不可变卦象事件。"`
}

// ChartResult is the output of deriving a full chart from an immutable event.
type ChartResult struct {
	Event liuyao.QiguaEventView `json:"qi_gua" jsonschema:"本次排盘原样回传的不可变卦象事件。"`
	Chart liuyao.ChartView      `json:"chart" jsonschema:"六爻盘面统一视图。"`
}
