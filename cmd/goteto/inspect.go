package main

import (
	"fmt"

	"github.com/icly-dev/goteto/internal/engine"
	"github.com/icly-dev/goteto/internal/sim"
)

func (s *server) inspect(req request) error {
	data, err := decodeData[inspectRequest](req.Data)
	if err != nil {
		return fmt.Errorf("inspect data: %w", err)
	}
	lf, err := s.file(data.ID)
	if err != nil {
		return fmt.Errorf("inspect: %w", err)
	}
	r, err := lf.runner(data.Round, data.Player)
	if err != nil {
		return fmt.Errorf("inspect: %w", err)
	}
	from := data.Frame
	to := from
	if data.To != nil {
		to = *data.To
	}
	if from < 0 || to < from || to > r.LastFrame() {
		return fmt.Errorf("inspect: frame range %d..%d is outside 0..%d", from, to, r.LastFrame())
	}
	frames, err := collectFrames(r, from, to)
	if err != nil {
		return fmt.Errorf("inspect: %w", err)
	}
	return s.respond("inspect", inspectResult{
		ID:        lf.ID,
		File:      lf.Path,
		Round:     r.Round(),
		Player:    r.Player(),
		LastFrame: r.LastFrame(),
		Frames:    frames,
	})
}

func (s *server) stream(req request) error {
	data, err := decodeData[inspectRequest](req.Data)
	if err != nil {
		return fmt.Errorf("stream data: %w", err)
	}
	lf, err := s.file(data.ID)
	if err != nil {
		return fmt.Errorf("stream: %w", err)
	}
	r, err := lf.runner(data.Round, data.Player)
	if err != nil {
		return fmt.Errorf("stream: %w", err)
	}
	from := data.Frame
	to := r.LastFrame()
	if data.To != nil && *data.To >= 0 {
		to = *data.To
	}
	if from < 0 || to < from || to > r.LastFrame() {
		return fmt.Errorf("stream: frame range %d..%d is outside 0..%d", from, to, r.LastFrame())
	}
	if err := r.Seek(from); err != nil {
		return fmt.Errorf("stream: %w", err)
	}
	for frame := from; frame <= to; frame++ {
		if frame > from && !r.Step() {
			return fmt.Errorf("stream: runner stopped at frame %d", frame-1)
		}
		attacks := r.Attacks()
		if attacks == nil {
			attacks = []engine.AttackEvent{}
		}
		if err := s.respond("frame", frameData{
			Frame:   frame,
			View:    r.View(),
			Attacks: attacks,
		}); err != nil {
			return err
		}
	}
	return s.respond("stream", streamResult{
		ID:        lf.ID,
		File:      lf.Path,
		Round:     r.Round(),
		Player:    r.Player(),
		From:      from,
		To:        to,
		LastFrame: r.LastFrame(),
		Done:      true,
	})
}

func collectFrames(r *sim.Runner, from, to int) ([]frameData, error) {
	if err := r.Seek(from); err != nil {
		return nil, err
	}
	frames := make([]frameData, 0, to-from+1)
	for frame := from; frame <= to; frame++ {
		if frame > from && !r.Step() {
			return nil, fmt.Errorf("runner stopped at frame %d", frame-1)
		}
		attacks := r.Attacks()
		if attacks == nil {
			attacks = []engine.AttackEvent{}
		}
		frames = append(frames, frameData{
			Frame:   frame,
			View:    r.View(),
			Attacks: attacks,
		})
	}
	return frames, nil
}
