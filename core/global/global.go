package global

import (
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/core/cst"
)

var (
	isDevMode  bool
	appVersion string
)

func Init(conf config.ConfigConstant, credential config.ConfigCredential) {
	isDevMode = conf.Application.DeployMode == string(cst.DeployModeDevelopment)
	appVersion = credential.AppVersion
}

func IsDevMode() bool {
	return isDevMode
}

func AppVersion() string {
	return appVersion
}
