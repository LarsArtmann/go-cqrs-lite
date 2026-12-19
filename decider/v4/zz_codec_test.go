package decider

import "github.com/larsartmann/go-codec"

func cbzCodec() codec.Codec        { return codec.CBORCodec{} }
func cbzDiag(b []byte) string      { d, _ := codec.Diagnose(b); return d }
