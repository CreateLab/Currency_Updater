package config

type Config struct {
	CurrencyLink string       `json:"currencyLink"`
	DB           DBConfig     `json:"db"`
	Server       ServerConfig `json:"server"`
}

type DBConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"dbname"`
	SSLMode  string `json:"sslmode"`
}

type ServerConfig struct {
	Port int `json:"port"`
}
