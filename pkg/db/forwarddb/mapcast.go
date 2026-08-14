//nolint:cyclop,funlen,gocognit // 类型转换
package forwarddb

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/dablelv/go-huge-util/conv"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/byteconv"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/json"
	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/model"
)

type fieldNamer func(reflect.StructField) string

func StdFieldNamer(field reflect.StructField) string {
	return field.Name
}

func JSONFieldNamer(field reflect.StructField) string {
	t := field.Tag.Get("json")
	tArr := strings.Split(t, ",")

	fieldName := field.Name

	if len(tArr) > 0 && len(tArr[0]) > 0 {
		switch tArr[0] {
		case "-":
			return ""
		default:
			return tArr[0]
		}
	}
	return strings.ToLower(fieldName)
}

func CastViaJSON(inMap map[string]string, target interface{}) map[string]interface{} {
	return cast(inMap, target, JSONFieldNamer, StdFieldNamer)
}

func Cast(inMap map[string]string, target interface{}) map[string]interface{} {
	return cast(inMap, target, StdFieldNamer, StdFieldNamer)
}

func cast(inMap map[string]string, target interface{},
	fieldNamer fieldNamer, fieldRenamer fieldNamer,
) map[string]interface{} {
	outMap := make(map[string]interface{}, len(inMap))

	structElems := reflect.TypeOf(target).Elem()
	structValues := reflect.ValueOf(target).Elem()

	for i := 0; i < structElems.NumField(); i++ {
		fieldName := fieldNamer(structElems.Field(i))

		if origVal, ok := inMap[fieldName]; ok {
			if iVal, err := stringToAny(origVal, structValues.Field(i).Interface()); err == nil {
				fieldName = fieldRenamer(structElems.Field(i))
				outMap[fieldName] = iVal
			}
		}
	}
	return outMap
}

func stringToAreaTarget(val string) (model.AreaTarget, error) {
	var target model.TargetInfo
	var areaTarget model.AreaTarget

	if err := json.Unmarshal(byteconv.StringToBytes(val), &target); err != nil {
		return model.AreaTarget{}, err
	}
	areaTarget.Area = make(map[string]struct{})
	for _, item := range strings.Split(target.Area, ",") {
		if item != "" {
			areaTarget.Area[item] = struct{}{}
		}
	}
	areaTarget.LiveArea = make(map[string]struct{})
	for _, item := range strings.Split(target.LiveArea, ",") {
		if item != "" {
			areaTarget.LiveArea[item] = struct{}{}
		}
	}
	return areaTarget, nil
}

func stringToTargeting(val string) (model.Targeting, error) {
	var t model.Targeting
	if err := json.Unmarshal(byteconv.StringToBytes(val), &t); err != nil {
		return model.Targeting{}, err
	}

	if len(t.Gender) > 0 {
		genderMap := make(map[int64]struct{}, len(t.Gender))
		for _, item := range t.Gender {
			genderMap[item] = struct{}{}
		}
		t.GenderMap = genderMap
	}

	if len(t.Age) > 0 {
		ageMap := make(map[int64]struct{}, len(t.Age))
		for _, item := range t.Age {
			ageMap[item] = struct{}{}
		}
		t.AgeMap = ageMap
	}

	if len(t.OS) > 0 {
		osMap := make(map[int64]struct{}, len(t.OS))
		for _, item := range t.OS {
			osMap[item] = struct{}{}
		}
		t.OSMap = osMap
	}

	if len(t.Interest) > 0 {
		interestMap := make(map[string]struct{}, len(t.Interest))
		for _, item := range t.Interest {
			interestMap[strconv.FormatInt(item, 10)] = struct{}{}
		}
		t.InterestMap = interestMap
	}

	if len(t.Time) > 0 {
		timeMap := make(map[int64]struct{}, len(t.Time)*model.HourNumPerDay)
		for weekDay, hours := range t.Time {
			for _, hour := range hours {
				timeMap[weekDay*model.WeekDayCoefficient+hour] = struct{}{}
			}
		}
		t.TimeMap = timeMap
	}

	if len(t.OrientationCrowd) > 0 {
		orientationCrowdMap := make(map[string]struct{}, len(t.OrientationCrowd))
		for _, crowd := range t.OrientationCrowd {
			orientationCrowdMap[crowd] = struct{}{}
		}
		t.OrientationCrowdMap = orientationCrowdMap
	}

	if len(t.ExcludeCrowd) > 0 {
		excludeCrowdMap := make(map[string]struct{}, len(t.ExcludeCrowd))
		for _, crowd := range t.ExcludeCrowd {
			excludeCrowdMap[crowd] = struct{}{}
		}
		t.ExcludeCrowdMap = excludeCrowdMap
	}
	return t, nil
}

func stringToAny(val string, valType interface{}) (interface{}, error) {
	switch valType.(type) {
	case bool:
		return strconv.ParseBool(val)
	case string:
		return val, nil
	case int:
		return strconv.Atoi(val)
	case int8:
		return strconv.ParseInt(val, 10, 8)
	case int16:
		return strconv.ParseInt(val, 10, 16)
	case int32:
		return strconv.ParseInt(val, 10, 32)
	case int64:
		return strconv.ParseInt(val, 10, 64)
	case uint:
		newVal, err := strconv.Atoi(val)
		return uint(newVal), err
	case uint8:
		return strconv.ParseUint(val, 10, 8)
	case uint16:
		return strconv.ParseUint(val, 10, 16)
	case uint32:
		return strconv.ParseUint(val, 10, 32)
	case uint64:
		return strconv.ParseUint(val, 10, 64)
	case float32:
		return strconv.ParseFloat(val, 32)
	case float64:
		return strconv.ParseFloat(val, 64)
	case []string:
		var r []string
		if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
			return nil, err
		}
		return r, nil
	case []int32:
		var r []int32
		if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
			return nil, err
		}
		return r, nil
	case []int64:
		var r []int64
		if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
			return nil, err
		}
		return r, nil
	case map[string]int:
		var r map[string]int
		if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
			return nil, err
		}
		return r, nil
	case map[int64]struct{}:
		ss := conv.SplitStrToSlice[int64](val, ",")
		r := make(map[int64]struct{}, len(ss))
		for _, s := range ss {
			r[s] = struct{}{}
		}
		return r, nil
	case map[int64]model.ZoneBidFactor:
		var bidFactors []model.ZoneBidFactor
		if err := json.Unmarshal(byteconv.StringToBytes(val), &bidFactors); err != nil {
			return nil, err
		}

		r := make(map[int64]model.ZoneBidFactor, len(bidFactors))
		for _, b := range bidFactors {
			r[b.ZoneID] = b
		}
		return r, nil
	case model.AreaTarget:
		return stringToAreaTarget(val)
	case model.Targeting:
		return stringToTargeting(val)
	default:
		return nil, fmt.Errorf("%s", "Type not handled")
	}
}
