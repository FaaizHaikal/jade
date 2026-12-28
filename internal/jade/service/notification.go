package service

import (
	"log"

	"jade/internal/constant"
	"jade/internal/jade/dao"
	"jade/internal/jade/service/setting"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

type DownloadNotifier interface {
	NotifyCompleted(record *dao.Download)
	NotifyFailed(record *dao.Download)
}

type downloadNotifier struct {
	settingReader setting.Reader
	service       *notifications.NotificationService
}

func NewDownloadNotifier(settingReader setting.Reader, service *notifications.NotificationService) DownloadNotifier {
	return &downloadNotifier{
		settingReader: settingReader,
		service:       service,
	}
}

func (n *downloadNotifier) NotifyCompleted(record *dao.Download) {
	if n.settingReader.GetSetting().General.AfterDownloadAction != constant.AfterDownloadActionShowNotification {
		return
	}

	if err := n.service.SendNotification(notifications.NotificationOptions{
		ID:                "download-completed-" + record.ID,
		Title:             "Download completed",
		Body:              record.FileName,
		InterruptionLevel: notifications.InterruptionLevelActive,
	}); err != nil {
		log.Printf("send download completed notification: %v", err)
	}
}

func (n *downloadNotifier) NotifyFailed(record *dao.Download) {
	if err := n.service.SendNotification(notifications.NotificationOptions{
		ID:                "download-failed-" + record.ID,
		Title:             "Download failed",
		Body:              record.FileName,
		InterruptionLevel: notifications.InterruptionLevelActive,
	}); err != nil {
		log.Printf("send download failed notification: %v", err)
	}
}
