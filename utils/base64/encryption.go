package base64

import "encoding/base64"

func Encode(str []byte) string {
    return base64.StdEncoding.EncodeToString(str)
}

func Decode(str []byte) (string, error) {
    bytes, err := base64.StdEncoding.DecodeString(string(str))
    if err != nil {
        return "", err
    }
    return string(bytes), nil
}
