import {
  DownloadCategory,
  DownloadStatus,
} from "../../../../bindings/jade/internal/constant";

export const STATUS_OPTIONS: { value: DownloadStatus; label: string }[] = [
  { value: DownloadStatus.DownloadStatusQueued, label: "Queued" },
  { value: DownloadStatus.DownloadStatusDownloading, label: "Downloading" },
  { value: DownloadStatus.DownloadStatusPaused, label: "Paused" },
  { value: DownloadStatus.DownloadStatusCompleted, label: "Completed" },
  { value: DownloadStatus.DownloadStatusFailed, label: "Failed" },
  { value: DownloadStatus.DownloadStatusCancelled, label: "Cancelled" },
];

export const CATEGORY_OPTIONS: { value: DownloadCategory; label: string }[] = [
  { value: DownloadCategory.DownloadCategoryGeneral, label: "General" },
  { value: DownloadCategory.DownloadCategoryDocument, label: "Documents" },
  { value: DownloadCategory.DownloadCategoryAudio, label: "Audio" },
  { value: DownloadCategory.DownloadCategoryImage, label: "Images" },
  { value: DownloadCategory.DownloadCategoryVideo, label: "Video" },
  { value: DownloadCategory.DownloadCategoryArchive, label: "Archives" },
  { value: DownloadCategory.DownloadCategoryProgram, label: "Programs" },
];
