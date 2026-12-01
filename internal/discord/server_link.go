package discord

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"sbibolet/internal/config"
	"sbibolet/internal/storage"
)

var snowflake = regexp.MustCompile(`^[0-9]{5,25}$`)

// guildMemberRoles se u Discordu zeptá (botem), jestli uživatel právě teď je na serveru, a jaké má role.
// Při chybě vrací false, takže se použije pozvánka.
func guildMemberRoles(discordUserID string) (bool, []string) {
	guildID := config.Cfg.DiscordGuildID
	if !snowflake.MatchString(guildID) || !snowflake.MatchString(discordUserID) {
		return false, nil
	}

	url := fmt.Sprintf("https://discord.com/api/v10/guilds/%s/members/%s", guildID, discordUserID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, nil
	}
	req.Header.Set("Authorization", "Bot "+config.Cfg.DiscordToken)

	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return false, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, nil
	}
	var m struct {
		Roles []string `json:"roles"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&m)
	return true, m.Roles
}

// hasAccessRole říká, jestli člen má aspoň jednu roli, kterou mu ověření přidělilo.
// Když se role serveru nepodaří načíst, nechává člena projít (nezablokuje ho kvůli výpadku).
func hasAccessRole(student *storage.Student, memberRoles []string) bool {
	serverRoles, err := guildRoles(config.Cfg.DiscordGuildID)
	if err != nil {
		return true
	}
	var want []string
	switch student.Role {
	case "Absolvent FM":
		want = append(want, resolveRoleID(serverRoles, "", "Absolvent FM"), resolveRoleID(serverRoles, config.GetFMStudentRoleID(), roleNameStudent))
	case "Zaměstnanec FM":
		want = append(want, resolveRoleID(serverRoles, config.GetFMStaffRoleID(), roleNameStaff))
	default:
		want = append(want, resolveRoleID(serverRoles, config.GetFMStudentRoleID(), roleNameStudent))
	}
	for _, w := range want {
		for _, r := range memberRoles {
			if w != "" && w == r {
				return true
			}
		}
	}
	return false
}

// ServerLink vrátí přímý odkaz na server, pokud na něm uživatel je a má své role.
// Jinak vrací pozvánku (volající ji bere jako znamení, že je třeba přístup obnovit).
func ServerLink(student *storage.Student, inviteURL string) string {
	member, roles := guildMemberRoles(student.DiscordID)
	return serverLink(member && hasAccessRole(student, roles), config.Cfg.DiscordGuildID, inviteURL)
}

func serverLink(isMember bool, guildID, inviteURL string) string {
	if isMember && snowflake.MatchString(guildID) {
		return "https://discord.com/channels/" + guildID
	}
	return inviteURL
}

// UserName vrátí uživatelské jméno Discord účtu (prázdné, pokud ho nelze zjistit)
func UserName(discordUserID string) string {
	if !snowflake.MatchString(discordUserID) {
		return ""
	}
	req, err := http.NewRequest("GET", "https://discord.com/api/v10/users/"+discordUserID, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Authorization", "Bot "+config.Cfg.DiscordToken)
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var u struct {
		Username string `json:"username"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&u)
	return u.Username
}
