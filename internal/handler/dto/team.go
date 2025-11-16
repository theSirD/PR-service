package dto

import "avito_test/internal/domain"

type TeamMember struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

type Team struct {
	TeamName string       `json:"team_name"`
	Members  []TeamMember `json:"members"`
}

func TeamToDomain(t Team) domain.Team {
	members := make([]domain.User, 0, len(t.Members))
	for _, m := range t.Members {
		members = append(members, domain.User{
			ID:       m.UserID,
			Username: m.Username,
			TeamName: t.TeamName,
			IsActive: m.IsActive,
		})
	}
	return domain.Team{
		Name:    t.TeamName,
		Members: members,
	}
}

func TeamFromDomain(team domain.Team) Team {
	members := make([]TeamMember, 0, len(team.Members))
	for _, m := range team.Members {
		members = append(members, TeamMember{
			UserID:   m.ID,
			Username: m.Username,
			IsActive: m.IsActive,
		})
	}
	return Team{
		TeamName: team.Name,
		Members:  members,
	}
}


