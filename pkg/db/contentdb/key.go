package contentdb

import (
	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

type Key struct {
	Type macro.ContentType
	ID   int64
}

func ConvertContentType(t macro.ContentType) content.DocType_Type {
	switch t {
	case macro.ContentType_QUESTION:
		return content.DocType_Question
	case macro.ContentType_ANSWER:
		return content.DocType_Answer
	case macro.ContentType_POST:
		return content.DocType_Article
	case macro.ContentType_ZVIDEO:
		return content.DocType_ZVideo
	}
	return content.DocType_Unknown
}

func RevertContentType(t content.DocType_Type) macro.ContentType {
	switch t {
	case content.DocType_Question:
		return macro.ContentType_QUESTION
	case content.DocType_Answer:
		return macro.ContentType_ANSWER
	case content.DocType_Article:
		return macro.ContentType_POST
	case content.DocType_ZVideo:
		return macro.ContentType_ZVIDEO
	}
	return macro.ContentType_UNKNOWN
}
