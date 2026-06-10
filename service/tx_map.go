package service

import (
	"encoding/json"
	"fmt"
	"go-amap-v2/pkg/config"
	"io"
	"log"
	"net/http"
	"net/url"
)

type TxMap struct {
}

const TX_GeoApiUrl = "https://apis.map.qq.com/ws/geocoder/v1/"

func (tx *TxMap) Geocode(address string) (g *GeoCodeInfo, err error) {
	params := url.Values{}
	params.Add("key", config.Conf.Txmap.Key)
	params.Add("address", address)
	resp, error := http.Get(TX_GeoApiUrl + "?" + params.Encode())
	if error != nil {
		fmt.Println(error.Error())
		return nil, error
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		body, _ := io.ReadAll(resp.Body)
		// 解析JSON响应体，提取所需数据
		var result map[string]any
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, err
		}

		// 根据腾讯地图API的实际响应结构提取经纬度
		if result["status"].(float64) != 0 {
			return &GeoCodeInfo{Address: address}, nil
		}

		resultData := result["result"].(map[string]any)
		location := resultData["location"].(map[string]any)
		lng := location["lng"].(float64)
		lat := location["lat"].(float64)
		// 解析后的地址部件
		addressComponents := resultData["address_components"].(map[string]any)
		province := addressComponents["province"].(string)
		city := addressComponents["city"].(string)
		district := addressComponents["district"].(string)
		street := addressComponents["street"].(string)
		// 行政区划信息
		ad_info := resultData["ad_info"].(map[string]any)
		adcode := ad_info["adcode"].(string)
		return &GeoCodeInfo{Address: address,
			Province: province,
			City:     city,
			District: district,
			Street:   street,
			Adcode:   adcode,
			Lng:      lng,
			Lat:      lat,
			Location: fmt.Sprintf("%f,%f", lng, lat),
		}, nil
	} else {
		return g, fmt.Errorf("HTTP request failed with status: %d", resp.StatusCode)
	}

}

func (tx *TxMap) ReGeocode(lng, lat float64) (g *GeoCodeInfo, err error) {
	log.Panicln("腾讯地址逆编码", lng, lat)
	return nil, nil
}
