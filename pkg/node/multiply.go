package node

import (
	"strings"

	"github.com/berquerant/ndql/pkg/util"
)

func (v *Op) Multiply(other *Op) (*Op, error) {
	switch d := v.data.(type) {
	case Float:
		return v.multiplyFloat(d, other)
	case Int:
		return v.multiplyInt(d, other)
	case Bool:
		if e, ok := other.Bool(); ok {
			return Bool(d.Raw() && e.Raw()).AsOp(), nil
		}
	case String:
		if util.OK(other.Int()) {
			return other.Multiply(v)
		}
	case Duration:
		switch other.data.(type) {
		case Float, Int:
			return other.Multiply(v)
		}
	}
	return nil, unavailable("Multiply", v, other)
}

func (v *Op) multiplyFloat(d Float, other *Op) (*Op, error) {
	switch e := other.data.(type) {
	case Float:
		return Float(util.Multiply(d, e)).AsOp(), nil
	case Int:
		return v.Multiply(util.Must(other.AsFloat()).AsOp())
	case Duration:
		return Duration(util.NewDuration(d.Raw(), e.Raw())).AsOp(), nil
	}
	return nil, unavailable("Multiply", v, other)
}

const maxStringRepeatBytes = 10 << 20

func (v *Op) multiplyInt(d Int, other *Op) (*Op, error) {
	switch e := other.data.(type) {
	case Float, Duration:
		return util.Must(v.AsFloat()).AsOp().Multiply(other)
	case Int:
		return Int(util.Multiply(d, e)).AsOp(), nil
	case String:
		if c := d.Raw(); c > 0 {
			s := e.Raw()
			if len(s) > 0 && c > maxStringRepeatBytes/int64(len(s)) {
				return nil, withUnavailable("Multiply", []*Op{v, other}, "repeated string exceeds max size %d bytes", maxStringRepeatBytes)
			}
			return String(strings.Repeat(s, int(c))).AsOp(), nil
		}
		return Default().String().AsOp(), nil
	}
	return nil, unavailable("Multiply", v, other)
}
