package itemsfeature

import (
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"gonum.org/v1/gonum/stat/distuv"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/metrics"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type RankerType int64

const (
	RankerTypeMaterial RankerType = iota
	RankerTypePlugin
)

type thompsonRanker struct {
	rankerType RankerType
}

func NewThompsonRanker(rankerType RankerType) *thompsonRanker {
	return &thompsonRanker{
		rankerType: rankerType,
	}
}

func (r *thompsonRanker) Prepare() error { return nil }
func (r *thompsonRanker) Destroy() error { return nil }

func (r *thompsonRanker) Process(
	env *macro.Env,
	ctx *macro.Context,
	user *macro.User,
	items macro.ItemList,
) error {
	switch r.rankerType {
	case RankerTypePlugin:
		for _, item := range items {
			itemCtx, ok := model.GetItemContext(item)
			if !ok {
				log.Warnf(env.Ctx(), "item %d has no context", item.CreativeID())
				continue
			}
			itemCtx.SelectedPluginID = r.pickPlugin(env, ctx, itemCtx.CreativeMeta)
		}
	default:
		for _, item := range items {
			itemCtx, ok := model.GetItemContext(item)
			if !ok {
				log.Warnf(env.Ctx(), "item %d has no context", item.CreativeID())
				continue
			}
			itemCtx.SelectedMaterial = r.pickMaterial(env, ctx, itemCtx.CreativeMeta, item.CreativeID())
		}
	}
	return nil
}

func (r *thompsonRanker) pickMaterial(env *macro.Env, ctx *macro.Context, creative *model.CreativeMeta, creativeID int64) *model.Material {
	if creative.Materials == nil {
		r.telemetryMaterial(ctx, false)
		return nil
	}
	r.telemetryMaterial(ctx, true)

	zlCtx, _ := model.GetContext(ctx)

	actions := creative.MaterialAct
	if len(actions) == 0 {

		env.GF().Increament("zplus.odysseus.creative_act.empty")
	}
	bestMaterial := model.Material{}
	materials := *creative.Materials
	for _, material := range materials {
		if material == nil {
			log.Errorf(env.Ctx(), "material %d is nil: %+v", creativeID, materials)
			continue
		}

		titleAlpha, titleBeta := parseAction(zlCtx.MaterialBeta, actions, "title", strconv.FormatInt(material.TitleID, 10))
		descAlpha, descBeta := parseAction(zlCtx.MaterialBeta, actions, "desc", strconv.FormatInt(material.DescID, 10))
		imageAlpha, imageBeta := parseAction(zlCtx.MaterialBeta, actions, "image", strconv.FormatInt(material.ImageID, 10))

		score := sampleFromBeta(titleAlpha, titleBeta) +
			sampleFromBeta(descAlpha, descBeta) +
			sampleFromBeta(imageAlpha, imageBeta)

		if score > bestMaterial.Score {
			bestMaterial = model.Material{
				GroupID: material.GroupID,
				TitleID: material.TitleID,
				DescID:  material.DescID,
				ImageID: material.ImageID,
				Score:   score,
			}
		}
	}
	if bestMaterial.Score > 0 {
		return &bestMaterial
	}

	env.GF().Increament("zplus.odysseus.material.empty")
	return nil
}

func (r *thompsonRanker) pickPlugin(env *macro.Env, ctx *macro.Context, creative *model.CreativeMeta) string {
	if len(creative.PluginIDs) == 0 && len(creative.PluginAct) == 0 {
		return ""
	}

	zlCtx, _ := model.GetContext(ctx)

	actions := creative.PluginAct
	if len(actions) == 0 {

		env.GF().Increament("zplus.odysseus.plugin_act.empty")
	}
	bestMaterial := creative.PluginIDs[0]
	bestScore := 0.0
	for pluginID := range actions {
		alpha, beta := parseAction(zlCtx.MaterialBeta, actions, "", pluginID)
		if score := sampleFromBeta(alpha, beta); score > bestScore {
			bestMaterial, bestScore = pluginID, score
		}
	}
	if bestScore > 0 {
		return bestMaterial
	}

	env.GF().Increament("zplus.odysseus.material.empty")
	return ""
}

func (r *thompsonRanker) telemetryMaterial(ctx *macro.Context, valid bool) {
	for name, value := range ctx.AbParams() {
		telemetryMaterial(name, value, valid)
	}
}

func parseAction(meta *model.BetaDisMeta, actionMap map[string]string, prefix string, itemID string) (alpha, beta float64) {
	initAlpha, initBeta := meta.Alpha, meta.Beta

	str, ok := actionMap[prefix+":"+itemID]
	if !ok {
		return initAlpha, initBeta
	}
	parts := strings.Split(str, ":")
	if len(parts) < 2 { //nolint:gomnd // 2 is the min length of parts
		return initAlpha, initBeta
	}
	alpha, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return initAlpha, initBeta
	}
	betaPlusAlpha, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return initAlpha, initBeta
	}
	beta = betaPlusAlpha - alpha
	return alpha + initAlpha, beta + initBeta
}

func sampleFromBeta(alpha, beta float64) float64 {
	if alpha <= 0 || beta <= 0 {
		return 0.0
	}
	return distuv.Beta{Alpha: alpha, Beta: beta}.Rand()
}

func telemetryMaterial(expName, expValue string, valid bool) {
	name := strings.Join([]string{
		metrics.Prefix, "material",
		"ab", expName, expValue,
		"valid", strconv.FormatBool(valid),
	}, ".")
	statsd.Increment(name)
}

func (r *thompsonRanker) Fallback(*macro.Env, *macro.Context, *macro.User, macro.ItemList) error {
	return nil
}
