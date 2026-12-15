package internal

import "time"

type AnalysisConfig struct {
	MaxTotalSteps   int
	SolverTimeoutMs uint
	AnalysisTimeout time.Duration
}

func DefaultAnalysisConfig() AnalysisConfig {
	return AnalysisConfig{
		MaxTotalSteps:   10000,
		SolverTimeoutMs: 5000,
		AnalysisTimeout: 30 * time.Second,
	}
}

func DefaultTestAnalysisConfig() AnalysisConfig {
	return AnalysisConfig{
		MaxTotalSteps:   200,
		SolverTimeoutMs: 5000,
		AnalysisTimeout: 30 * time.Second,
	}
}

type AnalysisStats struct {
	TotalSteps   int
	SolverChecks int
	Elapsed      time.Duration
}
