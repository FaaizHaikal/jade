package constant

type AppSettingKey string

const (
	AppSettingKeyGeneral AppSettingKey = "general"
	AppSettingKeyNetwork AppSettingKey = "network"
)

type AfterDownloadAction uint8

const (
	AfterDownloadActionDoNothing        AfterDownloadAction = 0
	AfterDownloadActionShowNotification AfterDownloadAction = 1
)

func (a AfterDownloadAction) Valid() bool {
	return a == AfterDownloadActionDoNothing || a == AfterDownloadActionShowNotification
}
