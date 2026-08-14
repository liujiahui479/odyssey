[toc]

# Odyssey

## What is Odyssey?

Odyssey is a zhi+ ad delivery platform designed for outside Zhihu impressions.

Cause 'outside' Zhihu is not a good name, so we call it 'Odyssey'.

## Why Odyssey?

- [ ] TODO

## How to use Odyssey?

### How to build? (for developers)

#### Prerequisites

- [Go](https://go.dev/) 1.20 or later

#### Build

```bash
$ make build
```

#### Run

```bash
$ ./bin/odysseus
```

### How to invoke? (for users)

Update configs/odysseus-cli.yaml and run the following command:

```shell
$ ./bin/odysseus-cli
```

## Roadmap

- [ ] Use Apollo namespace to manage configs, do not use a key on default namespace (application) to manage all configs.
- [x] Confirm RPC protocol, e.g. [gRPC](https://grpc.io/), [Thrift](https://thrift.apache.org/), etc.
- [x] Convert full request/response to proto.
- [x] Migrate logics
  from [content-deliver-assigner](https://git.in.zhihu.com/commercial/content-deliver-assigner), [zrec](https://git.in.zhihu.com/data/zrec/-/tree/master/commercial/zleague), [Recaller]()
  to Odysseus.
- [x] Use third part JSON package [sonic](https://github.com/bytedance/sonic) to replace `encoding/json`.
- [ ] Optimize performance.
    - [ ] Optimize cache hit rate.
    - [ ] Optimize filter order.
    - [ ] Use [go tool pprof](https://blog.golang.org/pprof) to profile CPU and memory.

## To-do (这里是业务 to-do，不是代码 to-do)

- [x] Content -> Industry 的过滤，源代码是在 recall 阶段实现的，现在需要在 filter。
- [ ] 为了提高精排效率，过滤需增加去重过滤，即同一个 content 只能出现一次。
    - CPC 可以按 CPC 的价格去重。
    - oCPC 可以按 oCPC 的价格去重。
    - CPC 和 oCPC 可以在精排后按 eCPM 去重。
- [ ] 实验
    - [ ] 实验仅读取指定实验组，避免实验域被污染。
    - [ ] 支持发布功能和combo逻辑
- [ ] 召回
    - [x] 全量召回
    - [x] 低预算召回
    - [x] 白名单召回
    - [x] 全量召回和低预算召回需要过滤白名单召回
- [ ] 特征
    - [x] 渠道补助 commercial/zleague/flow/feature/channel_bouns_factor.go
    - [ ] ~~渠道行业分 commercial/zleague/flow/feature/channel_industry_score.go~~ 暂停使用
    - [ ] ~~获取知盟内容对应的创意 ID commercial/zleague/flow/feature/content_creative_feature.go~~ 用于打平 content 和
      creative，当前迁移已在 merge 阶段打平，无需实现
    - [ ] ~~获取知盟内容的各种ID commercial/zleague/flow/feature/content_id_feature.go~~ 实为 CreativeMeta，已在 merge
      阶段获取，无需实现
    - [x] 获取内容预估统计值 commercial/zleague/flow/feature/content_score_stat.go
    - [x] 获取知盟各渠道上的统计数据 commercial/zleague/flow/feature/content_stat_feature.go
    - [x] 获取cpc订单期望成本 commercial/zleague/flow/feature/creative_exp_cpa_feature.go
    - [ ] ~~获取知盟内容的各种ID commercial/zleague/flow/feature/creative_id_feature.go~~ 实为 CreativeMeta，已在 merge
      阶段获取，无需实现
    - [x] 素材点击数据 commercial/zleague/flow/feature/creative_material_act_feature.go
    - [x] 素材组数据 commercial/zleague/flow/feature/creative_material_feature.go
    - [x] 创意素材行为数据 commercial/zleague/flow/feature/creative_stats_feature.go
    - [x] 获取账户ID维度信息 commercial/zleague/flow/feature/cust_id_feature.go
    - [x] 素材特征 commercial/zleague/flow/feature/material_feature.go
    - [x] 获取通过protobuf存取的特征 commercial/zleague/flow/feature/meta_pb_fetcher.go
    - [x] commercial/zleague/flow/feature/request_feature_copy.go
    - [ ] commercial/zleague/flow/feature/request_pb_fetcher.go
    - [x] 初始 Thompson Sampling 数据 commercial/zleague/flow/feature/request_redis_feature.go
    - [x] commercial/zleague/flow/feature/request_redis_feature_base.go
- [ ] 排序
    - [ ] 粗排
        - [x] 随机打乱顺序，截取 150 个素材。
        - [x] 根据实验判断是否需要增加截断数量
        - [x] 粗排截断为召回的内容填充「历史 ctr」信息。考虑改为特征
    - [ ] 精排
        - [x] Thompson Sampling 选取素材
    - [ ] 为了提高精排效率，排序需增加去重过滤，即同一个 content 只能出现一次。
- [ ] 编排
    - [ ] 全局特征可以和召回一起做
- [ ] ocpc 改为 Rank logic.
- [x] `logic` 包名与 `framework` 中的接口定义保持一致
- [ ] 错误日志梳理
- [ ] 素材并发读写问题。期望先读后写，按编排也是写stage先于读stage，实际并发读写。

## Best Practices

- **迁移逻辑需要把原实现的链接放在注释里，方便以后查看。**
- 禁止使用 map 进行数据存储，map 仅用于 Hash 映射。
- Never use `panic` in production code.
- Never use `utils`, `helpers`, `common`, `commons`, `base` as package name.
- [Package names](https://google.github.io/styleguide/go/decisions#package-names)
  Go package names should be short and contain only lowercase letters. A package name composed of multiple words should
  be left unbroken in all lowercase. For example, the package `tabwriter` is not named `tabWriter`, `TabWriter`, or
  `tab_writer`.

### References

[How to use interface](https://github.com/golang/go/wiki/CodeReviewComments#interfaces)

[Fasthttp best practices](https://github.com/valyala/fasthttp#fasthttp-best-practices)
