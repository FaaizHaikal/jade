import "./download.css";
import { useState } from "react";
import {
  DownloadCategory,
  DownloadStatus,
} from "../../bindings/jade/internal/constant";
import { Download } from "../../bindings/jade/internal/jade/response";
import DownloadList from "./download/components/DownloadList";
import DownloadPagination from "./download/components/DownloadPagination";
import DownloadToolbar from "./download/components/DownloadToolbar";

function DownloadsPanel() {
  const items: Download[] = [
    {
      id: "dl-001",
      url: "https://releases.example.com/studio-installer-2.4.0.dmg",
      fileName: "studio-installer-2.4.0.dmg",
      status: DownloadStatus.DownloadStatusQueued,
      category: DownloadCategory.DownloadCategoryArchive,
      destinationPath: "/Users/alex/Downloads/studio-installer-2.4.0.dmg",
      tempPath: "/Users/alex/Downloads/.tmp/dl-001.part",
      supportRanges: true,
      etag: '"8f4a2c-524288000"',
      lastError: "",
      createdAt: "2026-12-23T04:10:00.000Z",
      completedAt: null,
      totalBytes: 524288000, // 500 MB
      downloadedBytes: 235929600, // ~45%
    },
    {
      id: "dl-002",
      url: "https://media.example.com/episodes/ep-12-4k.mp4",
      fileName: "ep-12-4k.mp4",
      status: DownloadStatus.DownloadStatusDownloading,
      category: DownloadCategory.DownloadCategoryVideo,
      destinationPath: "/Users/alex/Downloads/ep-12-4k.mp4",
      tempPath: "/Users/alex/Downloads/.tmp/dl-002.part",
      supportRanges: true,
      etag: '"d19b7e-2147483648"',
      lastError: "",
      createdAt: "2026-12-23T04:18:30.000Z",
      completedAt: null,
      totalBytes: 2147483648, // 2 GB
      downloadedBytes: 1782579200, // ~83%
    },
  ];

  const [search, setSearch] = useState("");
  const [status, setStatus] = useState<DownloadStatus>(DownloadStatus.$zero);
  const [category, setCategory] = useState<DownloadCategory>(
    DownloadCategory.$zero,
  );
  const [page, setPage] = useState(1);

  const totalPages = 10;

  return (
    <div className="dl-panel">
      <DownloadToolbar
        search={search}
        onSearchChange={setSearch}
        status={status}
        onStatusChange={(v) => {
          setStatus(v);
          setPage(1);
        }}
        category={category}
        onCategoryChange={(v) => {
          setCategory(v);
          setPage(1);
        }}
        onAddUrl={() => console.log("open Add URL dialog")}
        onOpenSettings={() => console.log("open settings")}
      />

      <DownloadList items={items} isLoading={false} />

      <DownloadPagination
        page={page}
        totalPages={totalPages}
        onPageChange={setPage}
      />
    </div>
  );
}

export default DownloadsPanel;
