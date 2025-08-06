package jsontime

import (
    "bytes"
    "fmt"
    "time"
)

var UnmarshalTimeFormat = "2006-01-02 15:04:05"
var MarshalTimeFormat = "2006-01-02 15:04:05"

type Time time.Time

func (t Time) UnmarshalTimeFormat() string {
    return UnmarshalTimeFormat
}

func (t Time) MarshalTimeFormat() string {
    return MarshalTimeFormat
}

func (t *Time) UnmarshalJSON(b []byte) error {
    b = bytes.Trim(b, "\"")
    ext, err := time.Parse(t.UnmarshalTimeFormat(), string(b))
    if err != nil {
        return err
    }
    *t = Time(ext)
    return nil
}

func (t Time) MarshalJSON() ([]byte, error) {
    var stamp = fmt.Sprintf("\"%s\"", time.Time(t).Format(t.MarshalTimeFormat()))
    return []byte(stamp), nil
}
