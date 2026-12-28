import { DownloadStatus } from "../../../../bindings/jade/internal/constant";
import { Download } from "../../../../bindings/jade/internal/jade/dto/response";
import { formatBytes, formatDuration, formatRelative, formatSpeed } from "./format";

export type MetadataSegment = {
  text: string;
};

export function buildMetadata(
  download: Download,
): MetadataSegment[] {
  const done = formatBytes(download.downloadedBytes);
  const total = formatBytes(download.totalBytes);
  const percentage =
    download.totalBytes > 0
      ? Math.min(Math.round((download.downloadedBytes / download.totalBytes) * 100), 100)
      : 0;

  const metadata: MetadataSegment[] = [];

  const doneSize = () => {
    if (download.totalBytes > 0) metadata.push({ text: `${done} of ${total}` });
  };

  switch (download.status) {
    case DownloadStatus.DownloadStatusQueued:
      metadata.push({ text: "Queued" });
      if (download.totalBytes > 0) metadata.push({ text: total });
      break;

    case DownloadStatus.DownloadStatusDownloading:
      doneSize();
      if (download.totalBytes > 0) metadata.push({ text: `${percentage}%` });
      if (download.speed)
        metadata.push({ text: formatSpeed(download.speed, download.speedUnit) });
      if (download.speed && download.speed > 0)
        metadata.push({
          text: `${formatDuration((download.totalBytes - download.downloadedBytes) / download.speed)} left`,
        });
      break;

    case DownloadStatus.DownloadStatusPaused:
      metadata.push({ text: "Paused" });
      doneSize();
      if (download.totalBytes > 0) metadata.push({ text: `${percentage}%` });
      break;

    case DownloadStatus.DownloadStatusCancelled:
      metadata.push({ text: "Cancelled" });
      if (download.totalBytes > 0) metadata.push({ text: total });
      break;

    case DownloadStatus.DownloadStatusCompleted:
      if (download.totalBytes > 0) metadata.push({ text: total });
      if (download.completedAt)
        metadata.push({ text: formatRelative(download.completedAt) });
      break;

    case DownloadStatus.DownloadStatusFailed:
      metadata.push({ text: "Failed" });
      if (download.totalBytes > 0) metadata.push({ text: total });
      if (download.lastError) metadata.push({ text: download.lastError });
      break;
  }

  return metadata;
}
