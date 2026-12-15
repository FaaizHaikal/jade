CREATE TABLE IF NOT EXISTS downloads (
  id TEXT PRIMARY KEY NOT NULL,
  url TEXT NOT NULL,
  file_name TEXT NOT NULL,
  content_type TEXT NOT NULL,
  status INTEGER NOT NULL DEFAULT 0,
  category INTEGER NOT NULL DEFAULT 0,
  destination_path TEXT NOT NULL,
  temp_path TEXT NOT NULL,
  support_ranges INTEGER NOT NULL DEFAULT 0
    CHECK ( support_ranges IN(0, 1) ),
  max_connections INTEGER NOT NULL DEFAULT 8
    CHECK ( max_connections > 0 ),

  etag TEXT,
  last_error TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  completed_at INTEGER,

  total_bytes INTEGER,
  downloaded_bytes INTEGER NOT NULL DEFAULT 0,

  CHECK (total_bytes IS NULL OR total_bytes >= 0),
  CHECK (downloaded_bytes >= 0),
  CHECK (
    total_bytes IS NULL
      OR downloaded_bytes <= total_bytes
    )
);

CREATE INDEX idx_download_status ON downloads(status);
CREATE INDEX idx_download_created_at ON downloads(created_at DESC);
CREATE INDEX idx_download_file_name ON downloads(file_name);
CREATE INDEX idx_download_url ON downloads(url);

CREATE TABLE IF NOT EXISTS download_segments (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  download_id TEXT NOT NULL,
  segment_index INTEGER NOT NULL,
  start_byte INTEGER NOT NULL,
  end_byte INTEGER NOT NULL,
  downloaded_bytes INTEGER NOT NULL DEFAULT 0,
  status INTEGER NOT NULL DEFAULT 0,
  attempts INTEGER NOT NULL DEFAULT 0,

  last_error TEXT,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL,
  completed_at INTEGER,

  FOREIGN KEY (download_id)
    REFERENCES downloads(id)
    ON DELETE CASCADE,

  UNIQUE (download_id, segment_index),

  CHECK (segment_index >= 0),
  CHECK (start_byte >= 0),
  CHECK (end_byte >= start_byte),
  CHECK (downloaded_bytes >= 0),
  CHECK (
    downloaded_bytes <= end_byte - start_byte + 1
    ),
  CHECK (attempts >= 0)
);

CREATE INDEX idx_download_segments_download_id ON download_segments(download_id);
CREATE INDEX idx_download_segments_status ON download_segments(download_id, status);

CREATE TABLE IF NOT EXISTS settings (
  key TEXT PRIMARY KEY NOT NULL,
  value TEXT NOT NULL,
  updated_at INTEGER NOT NULL
);
