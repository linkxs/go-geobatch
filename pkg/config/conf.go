package config

import (
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

var Conf *ConfYaml = &ConfYaml{}

type ConfYaml struct {
	Amap struct {
		Key string `yaml:"key"`
		Qps int    `yaml:"qps"`
	} `yaml:"Amap"`

	Txmap struct {
		Key string `yaml:"key"`
		Qps int    `yaml:"qps"`
	} `yaml:"TxMap"`

	BaiduMap struct {
		Key string `yaml:"key"`
		Qps int    `yaml:"qps"`
	} `yaml:"BaiduMap"`
}

func LoadConfigYaml() {
	filePath := "configs/conf.yaml"
	data, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalf("读取配置文件失败 %v\n", err.Error())
	}

	if err := yaml.Unmarshal(data, Conf); err != nil {
		log.Fatalf("解析配置文件失败 %v\n", err.Error())
	}
	log.Println("Yaml Loading successful....")
}
