import {
  DownloadCategory,
  DownloadStatus,
} from "../../../../bindings/jade/internal/constant";
import { Search, ChevronDown, Plus, Settings } from "lucide-react";
import { ListQuery } from "../../../../bindings/jade/internal/jade/request";

type DownloadToolbarProps = {
  listQuery: ListQuery;
  setFilter: (key: string, value: string | undefined) => void;
  onAddUrl: () => void;
  onOpenSettings: () => void;
};

const STATUS_OPTIONS: { value: DownloadStatus; label: string }[] = [
  { value: DownloadStatus.$zero, label: "All statuses" },
  { value: DownloadStatus.DownloadStatusQueued, label: "Queued" },
  { value: DownloadStatus.DownloadStatusDownloading, label: "Downloading" },
  { value: DownloadStatus.DownloadStatusPaused, label: "Paused" },
  { value: DownloadStatus.DownloadStatusCompleted, label: "Completed" },
  { value: DownloadStatus.DownloadStatusFailed, label: "Failed" },
  { value: DownloadStatus.DownloadStatusCancelled, label: "Cancelled" },
];

const CATEGORY_OPTIONS: { value: DownloadCategory; label: string }[] = [
  { value: DownloadCategory.$zero, label: "All categories" },
  { value: DownloadCategory.DownloadCategoryGeneral, label: "General" },
  { value: DownloadCategory.DownloadCategoryDocument, label: "Documents" },
  { value: DownloadCategory.DownloadCategoryAudio, label: "Audio" },
  { value: DownloadCategory.DownloadCategoryImage, label: "Images" },
  { value: DownloadCategory.DownloadCategoryVideo, label: "Video" },
  { value: DownloadCategory.DownloadCategoryArchive, label: "Archives" },
  { value: DownloadCategory.DownloadCategoryProgram, label: "Programs" },
];

function DownloadToolbar({
  listQuery,
  setFilter,
  onAddUrl,
  onOpenSettings,
}: DownloadToolbarProps) {
  const filter = listQuery.Filter ?? {};

  return (
    <div className="dl-toolbar">
      <div className="dl-search">
        <span className="dl-search-icon">
          <Search size={14} />
        </span>
        <input
          className="dl-search-input"
          type="text"
          placeholder="Search downloads…"
          value={filter["fileName"] ?? ""}
          onChange={(e) => setFilter("fileName", e.target.value)}
          aria-label="Search downloads"
        />
      </div>

      <div className="dl-filter">
        <select
          className="dl-filter-select"
          value={filter["status"] ?? DownloadStatus.$zero}
          onChange={(e) => setFilter("status", e.target.value)}
          aria-label="Filter by status"
        >
          {STATUS_OPTIONS.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </select>
        <span className="dl-filter-chevron">
          <ChevronDown size={14} />
        </span>
      </div>

      <div className="dl-filter">
        <select
          className="dl-filter-select"
          value={filter["category"] ?? DownloadCategory.$zero}
          onChange={(e) => setFilter("category", e.target.value)}
          aria-label="Filter by category"
        >
          {CATEGORY_OPTIONS.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </select>
        <span className="dl-filter-chevron">
          <ChevronDown size={14} />
        </span>
      </div>

      <button className="dl-btn-primary" onClick={onAddUrl}>
        <Plus size={14} />
        Add URL
      </button>

      <button
        className="dl-btn-icon"
        onClick={onOpenSettings}
        title="Settings"
        aria-label="Settings"
      >
        <Settings size={14} />
      </button>
    </div>
  );
}

export default DownloadToolbar;
