package worker

import (
	"context"

	"lyra/internal/catalog"
	"lyra/internal/config"
	"lyra/internal/match"
	"lyra/internal/providers"
)

func (w *Worker) localMatch(ctx context.Context, t catalog.Track) (match.Local, error) {
	tags, err := w.Store.Tags(ctx, t.ID)
	if err != nil {
		return match.Local{}, err
	}
	local := match.Local{DurationMS: t.DurationMS}
	for _, tag := range tags {
		switch tag.Field {
		case "title":
			if local.Title == "" {
				local.Title = tag.Value
			}
		case "artist":
			local.Artists = append(local.Artists, tag.Value)
		case "album":
			if local.Album == "" {
				local.Album = tag.Value
			}
		}
	}
	return local, nil
}

func matchOptions(cfg config.Config) match.Options {
	return match.Options{
		DurationToleranceMS: cfg.Match.DurationToleranceMS,
		AutoScore:           cfg.Match.AutoScore,
		MinMargin:           cfg.Match.MinMargin,
	}
}

func matchEval(local match.Local, c providers.Candidate, cfg config.Config) match.Evaluation {
	return match.Evaluate(local, c, matchOptions(cfg))
}
