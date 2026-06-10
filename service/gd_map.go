package service

import (
	"encoding/json"
	"fmt"
	"go-amap-v2/pkg/config"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type GdMap struct {
}

const (
	GD_GeoApiUrl   = "https://restapi.amap.com/v3/geocode/geo"
	GD_ReGeoApiUrl = "https://restapi.amap.com/v3/geocode/regeo" //逆编码接口
)

func (gd *GdMap) Geocode(address string) (g *GeoCodeInfo, err error) {
	params := url.Values{}
	params.Add("key", config.Conf.Amap.Key)
	params.Add("address", address)
	resp, error := http.Get(GD_GeoApiUrl + "?" + params.Encode())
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

	// 根据高德地图API的实际响应结构提取经纬度
	if result["status"].(string) != "1" {
		fmt.Println("Geocoding failed", result)
		return &GeoCodeInfo{Address: address}, nil
	}
	// 解析后的地址部件
	resultData := result["geocodes"].([]interface{})
	geocode := resultData[0].(map[string]any)
	province := geocode["province"]
	city := geocode["city"]
	district := geocode["district"]
	street := geocode["street"]
	citycode := geocode["citycode"]
	// 分割经纬度
	location := geocode["location"].(string)
	longitude, latitude, found := strings.Cut(location, ",")
	var lng, lat float64
	if found {
		// 直接获得分割后的两个部分
		g, _ := strconv.ParseFloat(longitude, 64)
		t, _ := strconv.ParseFloat(latitude, 64)
		lng = g
		lat = t
	}
	return &GeoCodeInfo{Address: address,
		Province: fmt.Sprintf("%v", province),
		City:     fmt.Sprintf("%v", city),
		District: fmt.Sprintf("%v", district),
		Street:   fmt.Sprintf("%v", street),
		Adcode:   fmt.Sprintf("%v", citycode),
		Lng:      lng,
		Lat:      lat,
		Location: fmt.Sprintf("%f,%f", lng, lat),
	}, nil

}

func (gd *GdMap) ReGeocode(lat, lng float64) (g *GeoCodeInfo, err error) {
	log.Println("高德逆地址编码:", lng, lat)
	return nil, nil
}
