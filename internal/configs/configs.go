package configs

import "github.com/MrSametBurgazoglu/tracer/pkg/config"

func LoadEnvVars() (*EnvVars, error) {
	var ev EnvVars
	if err := config.LoadConfig(&ev); err != nil {
		return nil, err
	}
	return &ev, nil
}
