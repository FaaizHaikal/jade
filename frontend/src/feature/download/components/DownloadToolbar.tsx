import {
  DownloadCategory,
  DownloadStatus,
} from "../../../../bindings/jade/internal/constant";
import { Search, ChevronDown, Plus, Settings } from "lucide-react";
import { ListQuery } from "../../../../bindings/jade/internal/jade/dto/request";
import { CATEGORY_OPTIONS, STATUS_OPTIONS } from "../lib/options";

type DownloadToolbarProps = {
  listQuery: ListQuery;
  setFilter: (key: string, value: string | undefined) => void;
  onAddUrl: () => void;
  onOpenSettings: () => void;
};

function DownloadToolbar({
  listQuery,
  setFilter,
  onAddUrl,
  onOpenSettings,
}: DownloadToolbarProps) {
  const statusOptions = [
    { value: DownloadStatus.$zero, label: "All statuses" },
    ...STATUS_OPTIONS,
  ];

  const categoryOptions = [
    { value: DownloadCategory.$zero, label: "All categories" },
    ...CATEGORY_OPTIONS,
  ];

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
          {statusOptions.map((o) => (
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
          {categoryOptions.map((o) => (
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
