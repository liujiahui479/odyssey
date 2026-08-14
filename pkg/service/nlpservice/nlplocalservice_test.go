package nlpservice

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type NlpLocalServiceTestSuite struct {
	suite.Suite
	n NLPlocalservice
}

func TestNlpLocalServiceTestSuite(t *testing.T) {
	suite.Run(t, new(NlpLocalServiceTestSuite))
}

func (t *NlpLocalServiceTestSuite) SetupTest() {
	t.n = *NewNLPLocalService()
}

func (t *NlpLocalServiceTestSuite) TestCut() {
	assert.Equal(t.T(), []string{"2023", "秋冬", "款", "润唇膏", "段位", "榜", "，", "滋润", "保湿", "、", "去除", "死皮", "、", "淡化", "唇纹", "、", "性价比", "巨高", "的", "11", "款", "润唇膏", "！", "你", "用", "的", "润唇膏", "是", "什么", "段位", "？"}, t.n.Cut("2023秋冬款润唇膏段位榜，滋润保湿、去除死皮、淡化唇纹、性价比巨高的11款润唇膏！你用的润唇膏是什么段位？", true, false))
	assert.Equal(t.T(), []string{"2023", "秋冬", "款", "润唇膏", "段位", "榜", "滋润", "保湿", "去除", "死皮", "淡化", "唇纹", "性价比", "巨高", "11", "款", "润唇膏", "润唇膏", "段位"}, t.n.Cut("2023秋冬款润唇膏段位榜，滋润保湿、去除死皮、淡化唇纹、性价比巨高的11款润唇膏！你用的润唇膏是什么段位？", true, true))
}

func (t *NlpLocalServiceTestSuite) TestCosSim() {
	assert.Equal(t.T(), 0.40824829046386296, t.n.CosSim([]string{"买", "东西"}, []string{"买", "母婴", "用品"}))
	assert.Equal(t.T(), 0.0, t.n.CosSim([]string{"飞", "天"}, []string{"买", "母婴", "用品"}))
}

func (t *NlpLocalServiceTestSuite) TestCosSimAndRecall() {
	s, r := t.n.CosSimAndRecall([]string{"买", "东西"}, []string{"买", "母婴", "用品"})
	assert.Equal(t.T(), 0.40824829046386296, s)
	assert.Equal(t.T(), 0.5, r)
}

func (t *NlpLocalServiceTestSuite) TestTagAsCut() {
	assert.Equal(t.T(), []string{"西华", "师范", "大学", "师范大学", "学科", "历史", "考研", "教育", "综合", "中学", "历史", "教学", "学法", "教学法", "干货", "分享", "免费", "领取", "课程", "资料", "咨询"}, t.n.TagAsCut("西华师范大学045109学科历史考研（333教育综合/909中学历史教学法）上岸干货分享！免费领取课程资料和咨询", true))
}
