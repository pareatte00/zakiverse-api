package config

import "github.com/zakiverse/zakiverse-api/core/cst"

func InitConfig() (ConfigConstant, ConfigCredential) {
	loadEnvFile()
	conf := initConstant()
	credential := initCredential(conf.CredentialPrefix)

	setGlobalTimezone(conf.Application.Timezone)

	if conf.Application.DeployMode == cst.DeployModeProduction || conf.Application.DeployMode == cst.DeployModeStaging {
		setGinReleaseMode()
	}

	return conf, credential
}
