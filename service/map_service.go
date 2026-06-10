package service

type MapService interface {
	Geocode(address string) (g *GeoCodeInfo, err error)     // 获取经纬度
	ReGeocode(lat, lng float64) (g *GeoCodeInfo, err error) // 逆地址编码
}

// 地理编码信息通用结构
type GeoCodeInfo struct {
	Address  string  // 解析地址
	Province string  // 省份
	City     string  // 城市
	Citycode string  // 城市编码
	District string  // 区县
	Street   string  // 街道
	Number   string  // 门牌号
	Adcode   string  // 地区编码
	Location string  // 坐标点
	Level    string  // 地址级别
	Lng      float64 //经度
	Lat      float64 //纬度
}
