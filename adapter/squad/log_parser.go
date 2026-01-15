package squad

import (
	"regexp"
	"strconv"
	"time"

	"github.com/VagifPashayev/squadgo/model"
)

var (
	adminBroadcastPattern       = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquad: ADMIN COMMAND: Message broadcasted <(.+)> from (.+)`)
	logNewGamePattern           = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogWorld: Bringing World /([A-Za-z]+)/(?:Maps/)?([A-Za-z0-9_-]+)/(?:.+/)?([A-Za-z0-9_-]+)(?:\.[A-Za-z0-9_-]+)`)
	matchStateChangedPattern    = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogGameState: Match State Changed from ([A-Za-z]+) to ([A-Za-z]+)`)
	factionVoteWillStartPattern = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquad: Vote for Factions will start in ([0-9]+) seconds !`)
	playerSessionOpenedPattern  = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquad: PostLogin: NewPlayer: [^\s]+ .*PersistentLevel\.([^\s]+) \(IP: ([\d.]+) \| Online IDs: EOS: ([0-9a-f]{32}) steam: (\d+)\)`)
	playerSessionClosedPattern  = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogNet: UChannel::Close: Sending CloseBunch\. ChIndex == [0-9]+\. Name: \[UChannel\] ChIndex: [0-9]+, Closing: [0-9]+ \[UNetConnection\] RemoteAddr: ([\d.]+):[\d]+, Name: EOSIpNetConnection_[0-9]+, Driver: GameNetDriver EOSNetDriver_[0-9]+, IsServer: YES, PC: ([^ ]+PlayerController_C_[0-9]+), Owner: [^ ]+PlayerController_C_[0-9]+, UniqueId: RedpointEOS:([\d\w]+)/`)
	playerDamagedPattern        = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquad: Player:(.+) ActualDamage=([0-9.]+) from (.+) \(Online IDs: EOS: ([0-9a-f]{32}) steam: (\d{17}) \| Player Controller ID: ([^ ]+)\)\s*caused by ([A-Za-z_0-9-]+)_C`)
	playerPossessedPattern      = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquadTrace: \[DedicatedServer](?:ASQPlayerController::)?OnPossess\(\): PC=(.+) \(Online IDs: EOS: ([\w\d]{32}) steam: (\d{17})\) Pawn=([A-Za-z0-9_]+)_C`)
	playerUnpossessedPattern    = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquadTrace: \[DedicatedServer](?:ASQPlayerController::)?OnUnPossess\(\): PC=(.+) \(Online IDs: EOS: ([\w\d]{32}) steam: (\d{17})\)`)
	playerWoundedPattern        = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquadTrace: \[DedicatedServer](?:ASQSoldier::)?Wound\(\): Player:(.+) KillingDamage=(?:-)*([0-9.]+) from ([A-z_0-9]+) \(Online IDs: EOS: ([\w\d]{32}) steam: (\d{17}) \| Controller ID: ([\w\d]+)\) caused by ([A-z_0-9-]+)_C`)
	playerDiedPattern           = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquadTrace: \[DedicatedServer](?:ASQSoldier::)?Die\(\): Player:(.+) KillingDamage=(?:-)*([0-9.]+) from ([A-z_0-9]+) \(Online IDs: EOS: ([\w\d]{32}) steam: (\d{17}) \| Contoller ID: ([\w\d]+)\) caused by ([A-z_0-9-]+)_C`)
	playerRevivedPattern        = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquad: (.+) \(Online IDs: EOS: ([0-9a-f]{32}) steam: (\d{17})\) has revived (.+) \(Online IDs: EOS: ([0-9a-f]{32}) steam: (\d{17})\)\.`)
	playerSuicidePattern        = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquad: Warning: Suicide (.+)`)
	deployablePattern           = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquadTrace: \[DedicatedServer](?:ASQDeployable::)?TakeDamage\(\): ([A-z0-9_]+)_C_[0-9]+: ([0-9.]+) damage attempt by causer ([A-z0-9_]+)_C_[0-9]+ instigator (.+) with damage type ([A-z0-9_]+)_C health remaining ([0-9.]+)`)
	explosivePattern            = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquadTrace: \[DedicatedServer](?:ASQProjectile::)?ApplyExplosiveDamage\(\): HitActor=(\S+) DamageCauser=(\S+) DamageInstigator=(\S+) ExplosionLocation=V\((X=[\d\-.]+, Y=[\d\-.]+, Z=[\d\-.]+)\)`)
	roundEndedPattern           = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogGameState: Match State Changed from InProgress to WaitingPostMatch`)
	roundTicketsPattern         = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquadGameEvents: Display: Team ([0-9]), (.*) \( ?(.*?) ?\) has (won|lost) the match with ([0-9]+) Tickets on layer (.*) \(level (.*)\)!`)
	roundWinnerPattern          = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquadTrace: \[DedicatedServer](?:ASQGameMode::)?DetermineMatchWinner\(\): (.+) won on (.+)`)
	logSquadCreatedPattern      = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquad: (.+) \(Online IDs: EOS: ([0-9a-f]{32}) steam: (\d{17})\) has created Squad (\d+) \(Squad Name: (.+)\) on (.+)`)
	vehicleDamagedPattern       = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquadTrace: \[DedicatedServer](?:ASQVehicleSeat::)?TraceAndMessageClient\(\): (.+): (.+) damage taken by causer (.+) instigator \(Online Ids: (.+?)\) EOS: ([0-9a-f]{32}) steam: (\d{17}) health remaining (.+)`)
	serverTickRatePattern       = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]LogSquad: USQGameState: Server Tick Rate: ([0-9.]+)`)
	satConfigHookPattern        = regexp.MustCompile(`^\[([0-9.:-]+)]\[([ 0-9]*)]PIE: SATLog: SATAntiCheat:\s*(?:\[[^\]]+]\s*)?(.+?)\s+suspected\s+of\s+cheating:\s+(.+?)\s*$`)
)

// parseLogLine tries every known pattern and returns the first matching event,
// or nil if the line is not recognised.
func parseLogLine(line string) any {
	if e, ok := parseAdminBroadcast(line); ok {
		return e
	}
	if e, ok := parseLogNewGame(line); ok {
		return e
	}
	if e, ok := parseMatchStateChanged(line); ok {
		return e
	}
	if e, ok := parseFactionVoteWillStart(line); ok {
		return e
	}
	if e, ok := parsePlayerSessionOpened(line); ok {
		return e
	}
	if e, ok := parsePlayerSessionClosed(line); ok {
		return e
	}
	if e, ok := parsePlayerDamaged(line); ok {
		return e
	}
	if e, ok := parsePlayerPossessed(line); ok {
		return e
	}
	if e, ok := parsePlayerUnpossessed(line); ok {
		return e
	}
	if e, ok := parsePlayerWounded(line); ok {
		return e
	}
	if e, ok := parsePlayerDied(line); ok {
		return e
	}
	if e, ok := parsePlayerRevived(line); ok {
		return e
	}
	if e, ok := parsePlayerSuicide(line); ok {
		return e
	}
	if e, ok := parseDeployableDamaged(line); ok {
		return e
	}
	if e, ok := parseExplosiveDamaged(line); ok {
		return e
	}
	if e, ok := parseRoundEnded(line); ok {
		return e
	}
	if e, ok := parseRoundTickets(line); ok {
		return e
	}
	if e, ok := parseRoundWinner(line); ok {
		return e
	}
	if e, ok := parseLogSquadCreated(line); ok {
		return e
	}
	if e, ok := parseVehicleDamaged(line); ok {
		return e
	}
	if e, ok := parseServerTickRate(line); ok {
		return e
	}
	if e, ok := parseSatConfigHook(line); ok {
		return e
	}
	return nil
}

func parseAdminBroadcast(line string) (model.AdminBroadcast, bool) {
	m := adminBroadcastPattern.FindStringSubmatch(line)
	if m == nil {
		return model.AdminBroadcast{}, false
	}
	return model.AdminBroadcast{Raw: m[0], ChainID: m[2], Message: m[3], From: m[4], CapturedAt: parseLogTime(m[1])}, true
}

func parseLogNewGame(line string) (model.LogNewGame, bool) {
	m := logNewGamePattern.FindStringSubmatch(line)
	if m == nil {
		return model.LogNewGame{}, false
	}
	e := model.LogNewGame{Raw: m[0], ChainID: m[2], DLC: m[3], MapClassname: m[4], LayerClassname: m[5], CapturedAt: parseLogTime(m[1])}
	if len(e.LayerClassname) > 0 && e.LayerClassname == "Transition" {
		return model.LogNewGame{}, false
	}
	return e, true
}

func parseMatchStateChanged(line string) (model.MatchStateChanged, bool) {
	m := matchStateChangedPattern.FindStringSubmatch(line)
	if m == nil {
		return model.MatchStateChanged{}, false
	}
	return model.MatchStateChanged{Raw: m[0], ChainID: m[2], FromState: m[3], ToState: m[4], CapturedAt: parseLogTime(m[1])}, true
}

func parseFactionVoteWillStart(line string) (model.FactionVoteWillStart, bool) {
	m := factionVoteWillStartPattern.FindStringSubmatch(line)
	if m == nil {
		return model.FactionVoteWillStart{}, false
	}
	return model.FactionVoteWillStart{Raw: m[0], ChainID: m[2], StartsInSec: parseInt(m[3]), CapturedAt: parseLogTime(m[1])}, true
}

func parsePlayerSessionOpened(line string) (model.PlayerSessionOpened, bool) {
	m := playerSessionOpenedPattern.FindStringSubmatch(line)
	if m == nil {
		return model.PlayerSessionOpened{}, false
	}
	return model.PlayerSessionOpened{Raw: m[0], ChainID: m[2], SteamID: m[6], EOSID: m[5], PlayerController: m[3], IP: m[4], CapturedAt: parseLogTime(m[1])}, true
}

func parsePlayerSessionClosed(line string) (model.PlayerSessionClosed, bool) {
	m := playerSessionClosedPattern.FindStringSubmatch(line)
	if m == nil {
		return model.PlayerSessionClosed{}, false
	}
	return model.PlayerSessionClosed{Raw: m[0], ChainID: m[2], EOSID: m[5], PlayerController: m[4], IP: m[3], CapturedAt: parseLogTime(m[1])}, true
}

func parsePlayerDamaged(line string) (model.PlayerDamaged, bool) {
	m := playerDamagedPattern.FindStringSubmatch(line)
	if m == nil {
		return model.PlayerDamaged{}, false
	}
	return model.PlayerDamaged{Raw: m[0], ChainID: m[2], VictimName: m[3], Damage: parseFloat(m[4]), AttackerName: m[5], AttackerEOSID: m[6], AttackerSteamID: m[7], AttackerController: m[8], Weapon: m[9], CapturedAt: parseLogTime(m[1])}, true
}

func parsePlayerPossessed(line string) (model.PlayerPossessed, bool) {
	m := playerPossessedPattern.FindStringSubmatch(line)
	if m == nil {
		return model.PlayerPossessed{}, false
	}
	return model.PlayerPossessed{Raw: m[0], ChainID: m[2], Name: m[3], EOSID: m[4], SteamID: m[5], PossessClassname: m[6], Pawn: m[6] + "_C", CapturedAt: parseLogTime(m[1])}, true
}

func parsePlayerUnpossessed(line string) (model.PlayerUnpossessed, bool) {
	m := playerUnpossessedPattern.FindStringSubmatch(line)
	if m == nil {
		return model.PlayerUnpossessed{}, false
	}
	return model.PlayerUnpossessed{Raw: m[0], ChainID: m[2], Name: m[3], EOSID: m[4], SteamID: m[5], CapturedAt: parseLogTime(m[1])}, true
}

func parsePlayerWounded(line string) (model.PlayerWounded, bool) {
	m := playerWoundedPattern.FindStringSubmatch(line)
	if m == nil {
		return model.PlayerWounded{}, false
	}
	return model.PlayerWounded{Raw: m[0], ChainID: m[2], VictimName: m[3], Damage: parseFloat(m[4]), AttackerPlayerController: m[5], AttackerEOSID: m[6], AttackerSteamID: m[7], Weapon: m[9], CapturedAt: parseLogTime(m[1])}, true
}

func parsePlayerDied(line string) (model.PlayerDied, bool) {
	m := playerDiedPattern.FindStringSubmatch(line)
	if m == nil {
		return model.PlayerDied{}, false
	}
	return model.PlayerDied{Raw: m[0], ChainID: m[2], VictimName: m[3], Damage: parseFloat(m[4]), AttackerPlayerController: m[5], AttackerEOSID: m[6], AttackerSteamID: m[7], Weapon: m[9], CapturedAt: parseLogTime(m[1])}, true
}

func parsePlayerRevived(line string) (model.PlayerRevived, bool) {
	m := playerRevivedPattern.FindStringSubmatch(line)
	if m == nil {
		return model.PlayerRevived{}, false
	}
	return model.PlayerRevived{Raw: m[0], ChainID: m[2], ReviverName: m[3], ReviverEOSID: m[4], ReviverSteamID: m[5], VictimName: m[6], VictimEOSID: m[7], VictimSteamID: m[8], CapturedAt: parseLogTime(m[1])}, true
}

func parsePlayerSuicide(line string) (model.PlayerSuicide, bool) {
	m := playerSuicidePattern.FindStringSubmatch(line)
	if m == nil {
		return model.PlayerSuicide{}, false
	}
	return model.PlayerSuicide{Raw: m[0], ChainID: m[2], Name: m[3], CapturedAt: parseLogTime(m[1])}, true
}

func parseDeployableDamaged(line string) (model.DeployableDamaged, bool) {
	m := deployablePattern.FindStringSubmatch(line)
	if m == nil {
		return model.DeployableDamaged{}, false
	}
	return model.DeployableDamaged{Raw: m[0], ChainID: m[2], Deployable: m[3], Damage: parseFloat(m[4]), Weapon: m[5], PlayerName: m[6], DamageType: m[7], HealthRemaining: m[8], CapturedAt: parseLogTime(m[1])}, true
}

func parseExplosiveDamaged(line string) (model.ExplosiveDamaged, bool) {
	m := explosivePattern.FindStringSubmatch(line)
	if m == nil {
		return model.ExplosiveDamaged{}, false
	}
	return model.ExplosiveDamaged{Raw: m[0], ChainID: m[2], HitActor: m[3], DamageCauser: m[4], DamageInstigator: m[5], ExplosionLocation: m[6], CapturedAt: parseLogTime(m[1])}, true
}

func parseRoundEnded(line string) (model.RoundEnded, bool) {
	m := roundEndedPattern.FindStringSubmatch(line)
	if m == nil {
		return model.RoundEnded{}, false
	}
	return model.RoundEnded{Raw: m[0], ChainID: m[2], CapturedAt: parseLogTime(m[1])}, true
}

func parseRoundTickets(line string) (model.RoundTickets, bool) {
	m := roundTicketsPattern.FindStringSubmatch(line)
	if m == nil {
		return model.RoundTickets{}, false
	}
	return model.RoundTickets{Raw: m[0], ChainID: m[2], Team: parseInt(m[3]), Subfaction: m[4], Faction: m[5], Action: m[6], Tickets: parseInt(m[7]), Layer: m[8], Level: m[9], CapturedAt: parseLogTime(m[1])}, true
}

func parseRoundWinner(line string) (model.RoundWinner, bool) {
	m := roundWinnerPattern.FindStringSubmatch(line)
	if m == nil {
		return model.RoundWinner{}, false
	}
	return model.RoundWinner{Raw: m[0], ChainID: m[2], Winner: m[3], Layer: m[4], CapturedAt: parseLogTime(m[1])}, true
}

func parseLogSquadCreated(line string) (model.LogSquadCreated, bool) {
	m := logSquadCreatedPattern.FindStringSubmatch(line)
	if m == nil {
		return model.LogSquadCreated{}, false
	}
	return model.LogSquadCreated{Raw: m[0], ChainID: m[2], Name: m[3], EOSID: m[4], SteamID: m[5], SquadID: m[6], SquadName: m[7], TeamName: m[8], CapturedAt: parseLogTime(m[1])}, true
}

func parseVehicleDamaged(line string) (model.VehicleDamaged, bool) {
	m := vehicleDamagedPattern.FindStringSubmatch(line)
	if m == nil {
		return model.VehicleDamaged{}, false
	}
	return model.VehicleDamaged{Raw: m[0], ChainID: m[2], VictimVehicle: m[3], Damage: parseFloat(m[4]), AttackerVehicle: m[5], AttackerName: m[6], AttackerEOSID: m[7], AttackerSteamID: m[8], HealthRemaining: m[9], CapturedAt: parseLogTime(m[1])}, true
}

func parseServerTickRate(line string) (model.ServerTickRate, bool) {
	m := serverTickRatePattern.FindStringSubmatch(line)
	if m == nil {
		return model.ServerTickRate{}, false
	}
	return model.ServerTickRate{Raw: m[0], ChainID: m[2], TickRate: parseFloat(m[3]), CapturedAt: parseLogTime(m[1])}, true
}

func parseSatConfigHook(line string) (model.SatConfigHook, bool) {
	m := satConfigHookPattern.FindStringSubmatch(line)
	if m == nil {
		return model.SatConfigHook{}, false
	}
	return model.SatConfigHook{Raw: m[0], ChainID: m[2], PlayerName: m[3], CheatType: m[4], CapturedAt: parseLogTime(m[1])}, true
}

func parseLogTime(value string) time.Time {
	t, err := time.Parse("2006.01.02-15.04.05:000", value)
	if err != nil {
		return time.Now()
	}
	return t
}

func parseFloat(value string) float64 {
	n, _ := strconv.ParseFloat(value, 64)
	return n
}

func parseInt(value string) int {
	n, _ := strconv.Atoi(value)
	return n
}
