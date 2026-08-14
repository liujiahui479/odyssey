package tagdb

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
)

const (
	ProvienceLen = 3
	CityLen      = 4
)

const (
	AgeLower18   int64 = 4
	Age18To24    int64 = 0
	Age24To30    int64 = 6
	Age30To40    int64 = 7
	AgeUpperTo40 int64 = 8
	AgeUnknown   int64 = 5
)

const (
	GenderFemale  = 0
	GenderMale    = 1
	GenderUnknown = 2
)

type TagSDK struct {
	Citys     map[string]int64
	Provinces map[string]int64
}

func NewTagSDK() *TagSDK {
	_, filePath, _, _ := runtime.Caller(0)
	dataPath := filepath.Dir(filePath) + "/city_code.txt"
	file, err := os.Open(dataPath)
	if err != nil {
		return nil
	}
	buff := bufio.NewReader(file)
	provinces := make(map[string]int64)
	citys := make(map[string]int64)
	for {
		data, _, eof := buff.ReadLine()
		if eof == io.EOF {
			break
		}
		arr := strings.Split(string(data), " ")
		switch len(arr) {
		case ProvienceLen:
			code, err := strconv.ParseInt(arr[0], 10, 64)
			if err == nil && code > 0 {
				provinces[arr[2]] = code
			}
		case CityLen:
			code, err := strconv.ParseInt(arr[0], 10, 64)
			if err == nil && code > 0 {
				citys[arr[3]] = code
			}
		default:
			continue
		}
	}

	return &TagSDK{
		Citys:     citys,
		Provinces: provinces,
	}
}

func (ts *TagSDK) LiveCity(tagValues []*tag_core.TagValueInfo) int64 {
	if len(tagValues) == 0 {
		return 0
	}

	tagValue := tagValues[0].TagValue
	if cityCode, ok := ts.Citys[tagValue]; ok {
		return cityCode
	}

	if cityCode, ok := ts.Provinces[tagValue]; ok {
		return cityCode
	}
	return 0
}

func (ts *TagSDK) Gender(tagValues []*tag_core.TagValueInfo) int64 {
	if len(tagValues) == 0 {
		return GenderUnknown
	}

	switch tagValues[0].TagValue {
	case "Female":
		return GenderFemale
	case "Male":
		return GenderMale
	default:
		return GenderUnknown
	}
}

func (ts *TagSDK) Age(tagValues []*tag_core.TagValueInfo) int64 {
	if len(tagValues) == 0 {
		return AgeUnknown
	}

	switch tagValues[0].TagValue {
	case "Juvenile":
		return AgeLower18
	case "SmallYoungster":
		return Age18To24
	case "BigYoungster":
		return Age24To30
	case "MiddleYoungster":
		return Age30To40
	case "MiddleAge":
		return AgeUpperTo40
	default:
		return AgeUnknown
	}
}
