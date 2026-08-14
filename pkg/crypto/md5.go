package crypto

import (
	"crypto/md5"
	"encoding/hex"

	"git.in.zhihu.com/commercial/zplus-odyssey/pkg/byteconv"
)

func HexMD5(str string) string {
	if str == "" {
		return ""
	}
	hash := md5.New()
	hash.Write(byteconv.StringToBytes(str))
	return hex.EncodeToString(hash.Sum(nil))
}
