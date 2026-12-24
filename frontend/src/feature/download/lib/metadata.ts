import { DownloadStatus } from "../../../../bindings/jade/internal/constant";
import { Download } from "../../../../bindings/jade/internal/jade/dto/response";
import { formatBytes, formatDuration, formatRelative } from "./format";

export type MetadataSegment = {
  text: string;
};

export function buildMetadata(
  download: Download,
  speed?: number,
): MetadataSegment[] {
  const done = formatBytes(download.downloadedBytes);
  const total = formatBytes(download.totalBytes);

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
      if (speed) metadata.push({ text: `${formatBytes(speed)}/s` });
      if (speed && speed > 0)
        metadata.push({
          text: `${formatDuration((download.totalBytes - download.downloadedBytes) / speed)} left`,
        });
      break;

    case DownloadStatus.DownloadStatusPaused:
      metadata.push({ text: "Paused" });
      doneSize();
      break;

    case DownloadStatus.DownloadStatusCompleted:
      if (download.totalBytes > 0) metadata.push({ text: total });
      if (download.completedAt)
        metadata.push({ text: formatRelative(download.completedAt) });
      break;

    case DownloadStatus.DownloadStatusFailed:
      metadata.push({ text: "Failed" });
      if (download.lastError) metadata.push({ text: download.lastError });
      break;
  }

  return metadata;
}
