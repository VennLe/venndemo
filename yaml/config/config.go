package config

type User struct {
	Name string `yaml:"name"`
	Age  int    `yaml:"age"`
}

type Config struct {
	UserName string `yaml:"username"`
	Password string `yaml:"password"`
	User     User   `yaml:"user"`
}
