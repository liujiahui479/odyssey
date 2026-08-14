package resource

import (
	odypb "git.in.zhihu.com/one-rpc-go/grpc-zplus-odysseus/odysseus"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/service"
)

func (r *Resource) NewOdysseusService(res options.Resource[options.Odysseus]) (odypb.OdysseusServiceServer, error) {
	opt := res.Options
	switch res.Driver {
	case "v1":
		pipeline, err := r.GetPipeline(opt.Pipeline)
		if err != nil {
			return nil, err
		}
		return service.NewDeliverService(pipeline), nil
	default:
		return nil, unknownDriverError(res.Driver)
	}
}
