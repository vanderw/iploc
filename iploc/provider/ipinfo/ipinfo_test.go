package ipinfo

import "testing"

func TestIpInfo(t *testing.T) {
	ii := NewIpInfo("https://api.ipinfo.io/lite", "8e552c8da2bd34")
	geo, err := ii.Get("202.101.24.218")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(geo)
}
