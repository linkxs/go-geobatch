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

type BaiduMap struct {
}

const reverse_geocoding_url = "https://api.map.baidu.com/reverse_geocoding/v3/"

// 地理位置编码
func (bm *BaiduMap) Geocode(address string) (g *GeoCodeInfo, err error) {
	log.Println("百度地图地编码")
	return nil, nil
}

// 逆地址编码

func (bm *BaiduMap) ReGeocode(lat, lng float64) (g *GeoCodeInfo, err error) {
	params := url.Values{}
	params.Add("ak", config.Conf.BaiduMap.Key)
	params.Add("output", "json")
	params.Add("location", fmt.Sprintf("%f,%f", lat, lng))
	resp, error := http.Get(reverse_geocoding_url + "?" + params.Encode())
	if error != nil {
		fmt.Println(error.Error())
		return nil, error
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP request failed with status: %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	// 解析JSON响应体，提取所需数据
	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	// 根据百度地图API的实际响应结构提取信息
	if result["status"].(float64) != 0 {
		fmt.Println("Geocoding failed", result)
		return &GeoCodeInfo{Lat: lat, Lng: lng}, nil
	}
	// 解析后的地址部件
	resultData := result["result"].(map[string]any)
	formatted_address := resultData["formatted_address"].(string)
	addressComponent := resultData["addressComponent"].(map[string]any)
	province := addressComponent["province"].(string)
	city := addressComponent["city"].(string)
	district := addressComponent["district"].(string)
	street := addressComponent["street"].(string)
	adcode := addressComponent["adcode"].(string)

	return &GeoCodeInfo{Address: formatted_address,
		Province: province,
		City:     city,
		District: district,
		Street:   street,
		Adcode:   adcode,
		Lng:      lng,
		Lat:      lat,
		Location: fmt.Sprintf("%f,%f", lng, lat),
	}, nil
}
