package main

import "jade/internal/jade/service"

func main() {
	url := "https://download-cdn.jetbrains.com/idea/idea-2026.3.1.tar.gz?Expires=1796916231&Signature=j6hGQEOVGNVgS-VGDLuXYAvMClQ5kCg7zUI-v5nIf80h0SsPRMFD0pgeecKmRAPvgZDokyZOjbCdurifKPT0MIYdERC~eRPDy3dztXpomy9~~L8bZoWBo219fzYA4QIrjoAj2rKEz8Xv4wk93Cb6MglcsblVCCrhmAJ5VzL4AtQ9XGH-xyI8GiuXfqI~bSxn8slDGxC~0CQo~ThHTVGMAOq5IbzJqe7G5zCLAiEe5wJCYxzPo6gKInXDNubYfJqnfggf-f8xV3d3AekBoLOI6tmR1jG1W96AQqop9JXa15mLiF352enLsYOdTmWcNclX4y2FEkoazayJ7hRjtvyWzw__&Key-Pair-Id=K2PI9GMSMWJY0"

	downloadService, err := service.NewDownloadService()
	if err != nil {
		panic(err)
	}

	_, err = downloadService.Download(url)
	if err != nil {
		panic(err)
	}
}
