import { ChevronLeft, ChevronRight } from "lucide-react";

type DownloadPaginationProps = {
  page: number; // 1-indexed
  totalPages: number;
  onPageChange: (page: number) => void;
};

function getPages(current: number, total: number): (number | "ellipsis")[] {
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1);
  }
  if (current <= 3) return [1, 2, 3, 4, "ellipsis", total];
  if (current >= total - 2) {
    return [1, "ellipsis", total - 3, total - 2, total - 1, total];
  }
  return [1, "ellipsis", current - 1, current, current + 1, "ellipsis", total];
}

function DownloadPagination({
  page,
  totalPages,
  onPageChange,
}: DownloadPaginationProps) {
  if (totalPages <= 1) return null;

  const pages = getPages(page, totalPages);

  return (
    <nav className="dl-pagination" aria-label="Pagination">
      <button
        className="dl-page-btn"
        disabled={page <= 1}
        onClick={() => onPageChange(page - 1)}
        aria-label="Previous page"
      >
        <ChevronLeft size={14} />
      </button>

      {pages.map((p, i) =>
        p === "ellipsis" ? (
          <span key={`e-${i}`} className="dl-page-ellipsis" aria-hidden="true">
            …
          </span>
        ) : (
          <button
            key={p}
            className={`dl-page-btn${p === page ? " dl-page-btn--active" : ""}`}
            onClick={() => p !== page && onPageChange(p)}
            aria-label={`Page ${p}`}
            aria-current={p === page ? "page" : undefined}
          >
            {p}
          </button>
        ),
      )}

      <button
        className="dl-page-btn"
        disabled={page >= totalPages}
        onClick={() => onPageChange(page + 1)}
        aria-label="Next page"
      >
        <ChevronRight size={14} />
      </button>
    </nav>
  );
}

export default DownloadPagination;
