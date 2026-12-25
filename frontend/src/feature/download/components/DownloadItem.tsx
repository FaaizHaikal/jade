import { Fragment } from "react/jsx-runtime";
import { DownloadStatus } from "../../../../bindings/jade/internal/constant";
import { Download } from "../../../../bindings/jade/internal/jade/dto/response";
import { buildMetadata } from "../lib/metadata";
import DownloadActions from "./DownloadActions";
import { DownloadCategoryIcon } from "./DownloadCategoryIcon";

type DownloadItemProps = {
  item: Download;
  onChanged?: () => void;
};

function DownloadItem({ item, onChanged }: DownloadItemProps) {
  const progress =
    item.totalBytes > 0
      ? Math.min(item.downloadedBytes / item.totalBytes, 1)
      : 0;
  const percentage =
    item.status === DownloadStatus.DownloadStatusCompleted
      ? 100
      : Math.round(progress * 100);
  const isDownloading =
    item.status === DownloadStatus.DownloadStatusDownloading;
  const meta = buildMetadata(item);

  return (
    <div className="dl-card">
      <div className="dl-item">
        <div className="dl-info">
          <span className="dl-icon">
            <DownloadCategoryIcon category={item.category} />
          </span>
          <div className="dl-detail">
            <p className="dl-filename">{item.fileName}</p>
            <div className="dl-metadata">
              {meta.map((seg, i) => (
                <Fragment key={i}>
                  {i > 0 && <span className="dl-meta-sep" aria-hidden="true" />}
                  <span className="dl-meta">{seg.text}</span>
                </Fragment>
              ))}
            </div>
          </div>
        </div>
        <DownloadActions
          id={item.id}
          url={item.url}
          status={item.status}
          onChanged={onChanged}
        />
      </div>
      {isDownloading && (
        <div
          className="dl-progress-bar"
          role="progressbar"
          aria-valuenow={percentage}
          aria-valuemin={0}
          aria-valuemax={100}
        >
          <div
            className="dl-progress-fill"
            style={{ width: `${percentage}%` }}
          />
        </div>
      )}
    </div>
  );
}

export default DownloadItem;
