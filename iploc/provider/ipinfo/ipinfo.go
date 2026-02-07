package ipinfo

import (
	"encoding/json"
	"fmt"

	"github.com/vanderw/goskel/htp"
)

const (
	NAME = "ipinfo"
)

type IpInfo struct {
	url   string
	token string
}

func NewIpInfo(url, token string) *IpInfo {
	return &IpInfo{
		url:   url,
		token: token,
	}
}

type Response struct {
	Ip            string `json:"ip"`
	Asn           string `json:"asn"`
	AsName        string `json:"as_name"`
	AsDomain      string `json:"as_domain"`
	Country       string `json:"country"`
	CountryCode   string `json:"country_code"`
	ContinentCode string `json:"continent_code"`
	Continent     string `json:"continent"`
}

func (i *IpInfo) Name() string {
	return NAME
}

func (i *IpInfo) Get(ip string) (string, error) {
	statusCode, _, body, err := htp.Get(fmt.Sprintf("%s/%s?token=%s", i.url, ip, i.token), 3, map[string]string{
		"Accept": "application/json",
	})
	if err != nil {
		return "", err
	}
	if statusCode != 200 {
		return "", fmt.Errorf("ipinfo return faild status code: %d", statusCode)
	}
	resp := &Response{}
	err = json.Unmarshal(body, resp)
	if err != nil {
		return "", err
	}
	return resp.CountryCode, nil
}
