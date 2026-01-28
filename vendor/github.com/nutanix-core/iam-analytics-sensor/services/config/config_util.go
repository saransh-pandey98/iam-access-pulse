package config

import (
	"io/ioutil"
	"log"
	"time"

	yaml "gopkg.in/yaml.v2"
)

type Db struct {
	DbType string `yaml:"db_type"`
	IP     string `yaml:"ip"`
	Port   uint16 `yaml:"port"`
	File   string `yaml:"file"`
	Config Config `yaml:"config"`
}

type Ssl struct {
	Mode     string `yaml:"mode"`
	CaFile   string `yaml:"caFile"`
	KeyFile  string `yaml:"keyFile"`
	CertFile string `yaml:"certFile"`
}

type Config struct {
	Database              string              `yaml:"database"`
	SearchPathThemis      string              `yaml:"searchPathThemis"`
	SearchPathAuthn       string              `yaml:"searchPathAuthn"`
	User                  string              `yaml:"user"`
	Password              string              `yaml:"password"`
	HostRo                string              `yaml:"hostRo"`
	HostWrite             string              `yaml:"hostWrite"`
	Port                  uint16              `yaml:"port"`
	TLSMode               string              `yaml:"tls_mode"`
	Ssl                   Ssl                 `yaml:"ssl"`
	ConnectionTimeout     int                 `yaml:"connectionTimeout"`
	ConnectionParamsRo    PostgresConnections `yaml:"connectionRo"`
	ConnectionParamsWrite PostgresConnections `yaml:"connectionWrite"`
}

type PostgresConnections struct {
	MaxOpen              int           `json:"maxOpen" yaml:"maxOpen"`
	MaxIdle              int           `json:"maxIdle" yaml:"maxIdle"`
	MaxLifetimeInMinutes time.Duration `json:"maxLifetimeInMinutes" yaml:"maxLifetimeInMinutes"`
}

// Zk Config
type Zeus struct {
	Domain           string
	ZeusPort         uint16 `yaml:"zeusPort"`
	ZkSvc            string `yaml:"zkSvc"`
	IamEnabledZkpath string `yaml:"iamEnabledZkpath"`
}

// Conf Struct defining the config file structure
type Conf struct {
	Db   Db   `yaml:"db"`
	Zeus Zeus `yaml:"zeus"`
}

func (c *Conf) GetConf(configPath *string) *Conf {
	yamlFile, err := ioutil.ReadFile(*configPath)
	if err != nil {
		log.Printf("yamlFile.Get err   #%v ", err)
	}
	err = yaml.Unmarshal(yamlFile, c)
	if err != nil {
		log.Fatalf("Unmarshal: %v", err)
	}
	return c
}
