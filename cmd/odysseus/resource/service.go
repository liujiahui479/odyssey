package resource

import (
	"fmt"

	"git.in.zhihu.com/one-rpc-go/grpc-dmp_prod/dmp_prod"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/one-rpc-go/thrift-dmp_user_thrift/dmp_user_thrift"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	ccc "git.in.zhihu.com/thrift-go/commercial_content_center_thrift"
	"git.in.zhihu.com/thrift-go/search_rel_thrift"
	"git.in.zhihu.com/thrift-go/zrecall_service_thrift"
	"github.com/samber/lo"

	"git.in.zhihu.com/commercial/zplus-odyssey/cmd/odysseus/options"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/service/cccservice"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/service/dmpservice"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/service/nlpservice"
)

func (r *Resource) GetDmpService(name string) (dmp_user_thrift.UserService, error) {
	svc, ok := r.DmpService[name]
	if ok {
		return svc, nil
	}
	opt, ok := lo.Find(r.options.DmpService, func(opt options.Resource[options.Service]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	svc = r.NewDmpService(opt)
	r.DmpService[name] = svc
	return svc, err
}

func (r *Resource) NewDmpService(res options.Resource[options.Service]) dmp_user_thrift.UserService {
	switch res.Driver {
	case "thrift":
		return dmp_user_thrift.NewUserServiceClient(options.NewThriftClient(res.Options.RPC))
	default:
		return dmpservice.NewDmp()
	}
}

func (r *Resource) GetDmpProdService(name string) (dmp_prod.DmpProdServiceClient, error) {
	svc, ok := r.DmpProdService[name]
	if ok {
		return svc, nil
	}
	opt, ok := lo.Find(r.options.DmpProdService, func(opt options.Resource[options.Service]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	svc = r.NewDmpProdService(opt)
	r.DmpProdService[name] = svc
	return svc, err
}

func (r *Resource) NewDmpProdService(res options.Resource[options.Service]) dmp_prod.DmpProdServiceClient {
	switch res.Driver {
	case "grpc":
		cli, err := options.NewGRPCClient(res.Options.RPC)
		if err != nil {
			return nil
		}
		return dmp_prod.NewDmpProdServiceClient(cli)
	default:
		return nil
	}
}

func (r *Resource) GetTagCoreService(name string) (tag_core.TagServiceClient, error) {
	svc, ok := r.TagCoreService[name]
	if ok {
		return svc, nil
	}
	opt, ok := lo.Find(r.options.TagCoreService, func(opt options.Resource[options.Service]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	svc = r.NewTagCoreService(opt)
	r.TagCoreService[name] = svc
	return svc, err
}

func (r *Resource) NewTagCoreService(res options.Resource[options.Service]) tag_core.TagServiceClient {
	switch res.Driver {
	case "grpc":
		cli, err := options.NewGRPCClient(res.Options.RPC)
		if err != nil {
			return nil
		}
		return tag_core.NewTagServiceClient(cli)
	default:
		return nil
	}
}

func (r *Resource) GetCCCService(name string) (ccc.CommercialContentCenterService, error) {
	svc, ok := r.CCCService[name]
	if ok {
		return svc, nil
	}
	opt, ok := lo.Find(r.options.CCCService, func(opt options.Resource[options.Service]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	svc = r.NewCCCService(opt)
	r.CCCService[name] = svc
	return svc, err
}

func (r *Resource) NewCCCService(res options.Resource[options.Service]) ccc.CommercialContentCenterService {
	switch res.Driver {
	case "thrift":
		return ccc.NewCommercialContentCenterServiceClient(options.NewThriftClient(res.Options.RPC))
	default:
		return cccservice.NewCCC()
	}
}

func (r *Resource) GetPredictor(name string) (serving.PredictServiceClient, error) {
	svc, ok := r.Predictor[name]
	if ok {
		return svc, nil
	}
	opt, ok := lo.Find(r.options.Predictor, func(opt options.Resource[options.Service]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	svc, err = r.NewPredictor(opt)
	r.Predictor[name] = svc
	return svc, err
}

func (r *Resource) NewPredictor(res options.Resource[options.Service]) (serving.PredictServiceClient, error) {
	if res.Driver == "grpc" {
		cli, err := options.NewGRPCClient(res.Options.RPC)
		if err != nil {
			return nil, fmt.Errorf("failed to create grpc client: %w", err)
		}
		return serving.NewPredictServiceClient(cli), nil
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetZFeatureService(name string) (serving.FeatureServiceClient, error) {
	svc, ok := r.ZFeatureService[name]
	if ok {
		return svc, nil
	}
	opt, ok := lo.Find(r.options.ZFeatureService, func(opt options.Resource[options.Service]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	svc, err = r.NewZFeatureService(opt)
	r.ZFeatureService[name] = svc
	return svc, err
}

func (r *Resource) NewZFeatureService(res options.Resource[options.Service]) (serving.FeatureServiceClient, error) {
	if res.Driver == "grpc" {
		cli, err := options.NewGRPCClient(res.Options.RPC)
		if err != nil {
			return nil, fmt.Errorf("failed to create grpc client: %w", err)
		}
		return serving.NewFeatureServiceClient(cli), nil
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetQueryToEmbService(name string) (*search_rel_thrift.RelServiceClient, error) {
	svc, ok := r.QueryToEmbService[name]
	if ok {
		return svc, nil
	}
	opt, ok := lo.Find(r.options.QueryToEmbService, func(opt options.Resource[options.Service]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	svc, err = r.NewQueryToEmbService(opt)
	r.QueryToEmbService[name] = svc
	return svc, err
}

func (r *Resource) NewQueryToEmbService(res options.Resource[options.Service]) (*search_rel_thrift.RelServiceClient, error) {
	if res.Driver == "thrift" {
		return search_rel_thrift.NewRelServiceClient(options.NewThriftKlaraClient(res.Options.RPC)), nil
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetZrecallService(name string) (*zrecall_service_thrift.ThriftRecallServiceClient, error) {
	svc, ok := r.ZrecallService[name]
	if ok {
		return svc, nil
	}
	opt, ok := lo.Find(r.options.ZrecallService, func(opt options.Resource[options.Service]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	svc, err = r.NewZrecallService(opt)
	r.ZrecallService[name] = svc
	return svc, err
}

func (r *Resource) NewZrecallService(res options.Resource[options.Service]) (*zrecall_service_thrift.ThriftRecallServiceClient, error) {
	if res.Driver == "thrift" {
		return zrecall_service_thrift.NewThriftRecallServiceClient(options.NewThriftClient(res.Options.RPC)), nil
	}
	return nil, unknownDriverError(res.Driver)
}

func (r *Resource) GetNLPLocalService(name string) (*nlpservice.NLPlocalservice, error) {
	svc, ok := r.NLPLocalService[name]
	if ok {
		return svc, nil
	}
	opt, ok := lo.Find(r.options.NlpLocalService, func(opt options.Resource[options.Service]) bool {
		return opt.Name == name
	})
	if !ok {
		return nil, resourceNotFoundError(name)
	}
	var err error
	svc, err = r.NewNLPLocalService(opt)
	r.NLPLocalService[name] = svc
	return svc, err
}

func (r *Resource) NewNLPLocalService(res options.Resource[options.Service]) (*nlpservice.NLPlocalservice, error) {
	if res.Driver == "local" {
		return nlpservice.NewNLPLocalService(), nil
	}
	return nil, unknownDriverError(res.Driver)
}
