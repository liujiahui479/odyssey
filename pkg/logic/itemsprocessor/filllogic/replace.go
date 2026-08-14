package filllogic

import (
	"fmt"
	tr "net/url"
	"strings"

	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/crypto"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type replaceInfo struct {
	macro string
	value string
}
type macroReplace struct {
	tk *track
}

func newMacroReplace(tk *track) *macroReplace {
	return &macroReplace{tk: tk}
}

func (mp *macroReplace) replace(url string, ri *replaceInfo) string {
	if ri.value == "" {
		return url
	}
	return strings.ReplaceAll(url, ri.macro, ri.value)
}

func (mp *macroReplace) replaceThirdTrack(url string, pi *model.PromotionInfo) string {
	if url == "" {
		return ""
	}
	if strings.Contains(url, thirdTanx) {
		if pi != nil && pi.AgentID == aliUdAgentID {
			url = mp.replaceOSALiUd(url)
		}
		return mp.withDongFeng(url)
	}

	if strings.Contains(url, thirdMiaoZhen) {
		return mp.withMiaoZhen(url)
	}

	if strings.Contains(url, thirdYunTai) {
		return mp.withYunTai(url)
	}

	return mp.withDefault(url)
}

func (mp *macroReplace) withDefault(url string) string {
	original := strings.Contains(url, defaultOriginal)
	rtk := []*replaceInfo{
		{macro: defaultIP, value: mp.tk.userIP},
		{macro: defaultUA, value: mp.tk.userAgent},
		{macro: defaultSessionID, value: mp.tk.sessionID},
		{macro: defaultCreative, value: mp.tk.creativeID},
		{macro: defaultZhihuCreative, value: mp.tk.creativeID},
		{macro: defaultOAID, value: mp.tk.oaid},
		{macro: defaultAdvertiserID, value: mp.tk.advertiserID},
		{macro: defaultContentID, value: mp.tk.contentID},
		{macro: defaultContentType, value: mp.tk.contentType},
		mp.replaceWIKI(defaultWIKI),
		mp.replaceOS(defaultOS),
	}

	if mp.tk.landingURL != "" {
		rtk = append(rtk, &replaceInfo{macro: defaultLanding, value: tr.QueryEscape(mp.tk.landingURL)})
	}
	if original {
		rtk = append(rtk,
			&replaceInfo{macro: defaultIMEI, value: mp.tk.imei},
			&replaceInfo{macro: defaultAndroid, value: mp.tk.androidID},
			&replaceInfo{macro: defaultIDFA, value: mp.tk.idfa},
		)
	} else {
		rtk = append(rtk,
			&replaceInfo{macro: defaultIMEI, value: crypto.HexMD5(strings.ToLower(mp.tk.imei))},
			&replaceInfo{macro: defaultAndroid, value: crypto.HexMD5(strings.ToLower(mp.tk.androidID))},
			&replaceInfo{macro: defaultIDFA, value: crypto.HexMD5(strings.ToLower(mp.tk.idfa))},
		)
	}

	for _, ri := range rtk {
		url = mp.replace(url, ri)
	}

	if !strings.Contains(url, callBackDomain) {
		url = mp.replaceCallBackDefault(url, tanxCallBack)
	}
	return url
}

func (mp *macroReplace) withDongFeng(url string) string {
	rtk := []*replaceInfo{
		{macro: tanxIMEI, value: mp.tk.imei},
		{macro: tanxAID, value: mp.tk.adID},
		{macro: tanxCAMPAIGNID, value: mp.tk.campaignID},
		{macro: tanxCID, value: mp.tk.creativeID},
		{macro: tanxREQUESTID, value: mp.tk.sessionID},
		{macro: tanxADVID, value: mp.tk.advertiserID},
	}
	if mp.isReplaceIDFA() {
		rtk = append(rtk, &replaceInfo{macro: tanxIDFA, value: mp.tk.idfa})
	}
	for _, ri := range rtk {
		url = mp.replace(url, ri)
	}
	if mp.needReplaceCallBack() {
		url = mp.replaceCallBackDefault(url, tanxCallBack)
	}
	return url
}

func (mp *macroReplace) withMiaoZhen(url string) string {
	rtk := []*replaceInfo{
		{macro: miaoZhenIP, value: mp.tk.userIP},
		{macro: miaoZhenRequestID, value: mp.tk.requestID},
		{macro: miaoZhenIMEI, value: crypto.HexMD5(strings.ToLower(mp.tk.imei))},
		mp.replaceOS(miaoZhenOS),
	}
	if mp.isReplaceIDFA() {
		rtk = append(rtk, &replaceInfo{macro: miaoZhenIDFA, value: mp.tk.idfa})
	}
	for _, ri := range rtk {
		url = mp.replace(url, ri)
	}
	if mp.needReplaceCallBack() {
		url = mp.replaceCallBackDefault(url, miaoZhenCallBack)
	}
	return url
}

func (mp *macroReplace) withYunTai(url string) string {
	url = mp.withDefault(url)

	rtk := []*replaceInfo{}
	if caidInfo := mp.replaceCAIDWithYunTai(); caidInfo != nil {
		rtk = append(rtk, caidInfo)
	}

	for _, ri := range rtk {
		url = mp.replace(url, ri)
	}

	return url
}

func (mp *macroReplace) replaceCAIDWithYunTai() *replaceInfo {
	if mp.tk.platform != model.PlatformIOS {
		return nil
	}
	if mp.tk.caid == "" && mp.tk.caid2 == "" {
		return nil
	}

	caidMix := fmt.Sprintf("[{\"version\":\"%s\"},{\"version2\":\"%s\"}]", mp.tk.caid, mp.tk.caid2)

	return &replaceInfo{macro: yunTaiCAID, value: tr.QueryEscape(caidMix)}
}

func (mp *macroReplace) replaceOS(macro string) *replaceInfo {
	switch mp.tk.platform {
	case model.PlatformIOS:
		return &replaceInfo{macro: macro, value: "1"}
	case model.PlatformAndroid:
		return &replaceInfo{macro: macro, value: "0"}
	default:
		return &replaceInfo{macro: macro, value: "3"}
	}
}

func (mp *macroReplace) replaceOSALiUd(url string) string {
	switch mp.tk.platform {
	case model.PlatformIOS:
		url = strings.ReplaceAll(url, defaultOS, "1")
	case model.PlatformAndroid:
		url = strings.ReplaceAll(url, defaultOS, "2")
	default:
		url = strings.ReplaceAll(url, defaultOS, "3")

	}
	return url
}

func (mp *macroReplace) replaceWIKI(macro string) *replaceInfo {
	switch mp.tk.networkType {
	case networkTypeWIFI:
		return &replaceInfo{macro: macro, value: "1"}
	case networkType2G, networkType3G, networkType4G:
		return &replaceInfo{macro: macro, value: "0"}
	default:
		return &replaceInfo{macro: macro, value: "0"}
	}
}

func (mp *macroReplace) needReplaceCallBack() bool {
	if mp.tk.typ == trackTypeViewX || mp.tk.typ == trackTypeClick {
		return true
	}
	return false
}

func (mp *macroReplace) isReplaceIDFA() bool {

	var isShieldAdvertiserID bool
	shieldAdvertiserIDs := config.GetStringArray("shield_idfa_advertiser_ids", ",", []string{})
	for _, aid := range shieldAdvertiserIDs {
		if aid == mp.tk.advertiserID {
			isShieldAdvertiserID = true
			break
		}
	}

	if mp.tk.cb.params.platform == model.PlatformIOS && isShieldAdvertiserID && mp.tk.baseTrack.isDuIDFA {
		return false
	}
	return true
}

func (mp *macroReplace) replaceCallBackDefault(u, macro string) string {
	mp.tk.cb.newCallBackURL()
	cbURL := tr.QueryEscape(mp.tk.cb.url)
	if strings.Contains(u, macro) {
		u = strings.ReplaceAll(u, macro, cbURL)
	}
	return u
}
