package playerStats

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type SportType string

const (
    SportBasketball SportType = "basketball"
    SportBaseball   SportType = "baseball"
    SportFootball   SportType = "football"
    SportSoccer     SportType = "soccer"
    SportHockey     SportType = "hockey"
    SportF1         SportType = "f1"
)

type PlayerStats struct {
    ID        int         `json:"id"`
    PlayerID  string      `json:"player_id"`
    LeagueID  string      `json:"league_id"`
    TeamID    string       `json:"team_id"`
    Season    string          `json:"season"`
    Sport     SportType       `json:"sport"`
    Stats     json.RawMessage `json:"stats"`
    CreatedAt time.Time       `json:"created_at"`
    UpdatedAt time.Time       `json:"updated_at"`
}

type BasketballStats struct {
    GamesPlayed   int     `json:"games_played"`
    GamesStarted  int     `json:"games_started"`
    MinutesPlayed float64 `json:"minutes_played"`
    PointsPerGame float64 `json:"points_per_game"`
    Rebounds      float64 `json:"rebounds_per_game"`
    Assists       float64 `json:"assists_per_game"`
    Steals        float64 `json:"steals_per_game"`
    Blocks        float64 `json:"blocks_per_game"`
    FieldGoalPct  float64 `json:"field_goal_pct"`
    ThreePointPct float64 `json:"three_point_pct"`
    FreeThrowPct  float64 `json:"free_throw_pct"`
}

type BaseballStats struct {
    GamesPlayed    int     `json:"games_played"`
    GamesStarted   int     `json:"games_started"`
    AtBats         int     `json:"at_bats"`
    BattingAverage float64 `json:"batting_average"`
    HomeRuns       int     `json:"home_runs"`
    RBI            int     `json:"rbi"`
    OBP            float64 `json:"on_base_pct"`
    SluggingPct    float64 `json:"slugging_pct"`
    ERA            float64 `json:"era"`
    StrikeOuts     int     `json:"strikeouts"`
    WHIP           float64 `json:"whip"`
}

type FootballStats struct {
    GamesPlayed    int     `json:"games_played"`
    GamesStarted   int     `json:"games_started"`
    PassingYards   int     `json:"passing_yards"`
    PassingTDs     int     `json:"passing_tds"`
    Interceptions  int     `json:"interceptions"`
    RushingYards   int     `json:"rushing_yards"`
    RushingTDs     int     `json:"rushing_tds"`
    Receptions     int     `json:"receptions"`
    ReceivingYards int     `json:"receiving_yards"`
    ReceivingTDs   int     `json:"receiving_tds"`
    QBRating       float64 `json:"qb_rating"`
}

type SoccerStats struct {
    GamesPlayed   int     `json:"games_played"`
    GamesStarted  int     `json:"games_started"`
    MinutesPlayed float64 `json:"minutes_played"`
    Goals         int     `json:"goals"`
    Assists       int     `json:"assists"`
    Shots         int     `json:"shots"`
    ShotsOnTarget int     `json:"shots_on_target"`
    PassAccuracy  float64 `json:"pass_accuracy"`
    Tackles       int     `json:"tackles"`
    CleanSheets   int     `json:"clean_sheets"`
    SavePct       float64 `json:"save_pct"`
}

type HockeyStats struct {
    GamesPlayed  int     `json:"games_played"`
    GamesStarted int     `json:"games_started"`
    Goals        int     `json:"goals"`
    Assists      int     `json:"assists"`
    Points       int     `json:"points"`
    PlusMinus    int     `json:"plus_minus"`
    PenaltyMins  int     `json:"penalty_minutes"`
    ShotsOnGoal  int     `json:"shots_on_goal"`
    SavePct      float64 `json:"save_pct"`
    GAA          float64 `json:"goals_against_avg"`
}

type F1Stats struct {
    RacesEntered        int     `json:"races_entered"`
    RacesFinished       int     `json:"races_finished"`
    DNFs                int     `json:"dnfs"`
    Wins                int     `json:"wins"`
    Podiums             int     `json:"podiums"`
    PolePositions       int     `json:"pole_positions"`
    FastestLaps         int     `json:"fastest_laps"`
    ChampionshipPoints  float64 `json:"championship_points"`
    ChampionshipStandig int     `json:"championship_standing"`
    AvgFinishPosition   float64 `json:"avg_finish_position"`
}

type PlayerStatsService struct {
	db *sql.DB
}

func NewPlayerStatsService(db *sql.DB) *PlayerStatsService {
	return &PlayerStatsService{
		db: db,
	}
}

func (s *PlayerStatsService) CreatePlayerStatsTable(db *sql.DB) error {
    createPlayerStatsTableSQL := `
    CREATE TABLE IF NOT EXISTS player_stats (
        id SERIAL PRIMARY KEY,
        player_id VARCHAR(26) NOT NULL,
        league_id VARCHAR(26) NOT NULL,
        team_id VARCHAR(26) NOT NULL,
        season VARCHAR(20) NOT NULL,
        sport VARCHAR(20) NOT NULL,
        stats JSONB NOT NULL,
        created_at TIMESTAMP NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
        FOREIGN KEY (player_id) REFERENCES players(player_id),
    	FOREIGN KEY (team_id) REFERENCES teams(team_id)
    );
    `

    _, err := s.db.Exec(createPlayerStatsTableSQL)
    if err != nil {
        return err
    }

    return nil
}

func NewPlayerStats(playerID, leagueID, teamID, season string, sport SportType, stats interface{}) *PlayerStats {
    ps := &PlayerStats{
        PlayerID: playerID,
        LeagueID: leagueID,
        TeamID:   teamID,
        Season:   season,
        Sport:    sport,
    }
    if stats != nil {
        b, err := json.Marshal(stats)
        if err == nil {
            ps.Stats = b
        }
    }
    return ps
}

func (s *PlayerStatsService) CreatePlayerStats(ps *PlayerStats) error {
    insertPlayerStatsSQL := `
    INSERT INTO player_stats (player_id, league_id, team_id, season, sport, stats)
    VALUES ($1, $2, $3, $4, $5, $6)
    RETURNING id;
    `

    err := s.db.QueryRow(insertPlayerStatsSQL, ps.PlayerID, ps.LeagueID, ps.TeamID, ps.Season, ps.Sport, []byte(ps.Stats),).Scan(&ps.ID)
    if err != nil {
        return err
    }
    return nil
}

func (ps *PlayerStats) GetStats() (interface{}, error) {
    switch ps.Sport {
    case SportBasketball:
        var s BasketballStats
        return &s, json.Unmarshal(ps.Stats, &s)
    case SportBaseball:
        var s BaseballStats
        return &s, json.Unmarshal(ps.Stats, &s)
    case SportFootball:
        var s FootballStats
        return &s, json.Unmarshal(ps.Stats, &s)
    case SportSoccer:
        var s SoccerStats
        return &s, json.Unmarshal(ps.Stats, &s)
    case SportHockey:
        var s HockeyStats
        return &s, json.Unmarshal(ps.Stats, &s)
    case SportF1:
        var s F1Stats
        return &s, json.Unmarshal(ps.Stats, &s)
    default:
        return nil, fmt.Errorf("unsupported sport type: %s", ps.Sport)
    }
}

func (ps *PlayerStats) SetStats(stats interface{}) error {
    b, err := json.Marshal(stats)
    if err != nil {
        return fmt.Errorf("failed to marshal stats: %w", err)
    }
    ps.Stats = b
    return nil
}
