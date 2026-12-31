package data

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"unicode"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

// Emoji representa um emoji custom do Discord.
type Emoji struct {
	Name     string
	ID       snowflake.ID
	Animated bool
	Mention  string
}

func newEmoji(name string, id snowflake.ID, animated bool) Emoji {
	prefix := ""
	if animated {
		prefix = "a"
	}
	return Emoji{
		Name:     name,
		ID:       id,
		Animated: animated,
		Mention:  fmt.Sprintf("<%s:%s:%s>", prefix, name, id.String()),
	}
}

// String retorna a menção <:name:id> ou <a:name:id>.
func (e Emoji) String() string { return e.Mention }

// Component retorna o emoji para uso em botões/selects.
func (e Emoji) Component() discord.ComponentEmoji {
	return discord.ComponentEmoji{
		ID:       e.ID,
		Name:     e.Name,
		Animated: e.Animated,
	}
}

// Emojis contém todos os emojis tipados.
type Emojis struct {
	Static   StaticEmojis
	Animated AnimatedEmojis

	staticMap   map[string]Emoji
	animatedMap map[string]Emoji
}

// Get busca por nome em ambos os mapas (útil para nomes dinâmicos).
func (e Emojis) Get(name string) (Emoji, bool) {
	if emoji, ok := e.staticMap[name]; ok {
		return emoji, true
	}
	emoji, ok := e.animatedMap[name]
	return emoji, ok
}

type emojisFile struct {
	Static   map[string]snowflake.ID `json:"static"`
	Animated map[string]snowflake.ID `json:"animated"`
}

// loadEmojis lê o emojis.json do disco e preenche os mapas + a struct tipada.
func loadEmojis(path string) (Emojis, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Emojis{}, fmt.Errorf("read %s: %w", path, err)
	}

	var file emojisFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return Emojis{}, fmt.Errorf("parse %s: %w", path, err)
	}

	e := Emojis{
		staticMap:   make(map[string]Emoji, len(file.Static)),
		animatedMap: make(map[string]Emoji, len(file.Animated)),
	}

	for name, id := range file.Static {
		e.staticMap[name] = newEmoji(name, id, false)
	}
	for name, id := range file.Animated {
		e.animatedMap[name] = newEmoji(name, id, true)
	}

	// Preenche os campos tipados (Add, Hammer, IconsGithub, ...) a partir dos mapas.
	fillFromMap(reflect.ValueOf(&e.Static).Elem(), e.staticMap)
	fillFromMap(reflect.ValueOf(&e.Animated).Elem(), e.animatedMap)

	return e, nil
}

// fillFromMap casa o nome do campo Go com a chave do JSON via toSnake.
func fillFromMap(v reflect.Value, m map[string]Emoji) {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		key := toSnake(field.Name)
		if emoji, ok := m[key]; ok {
			v.Field(i).Set(reflect.ValueOf(emoji))
		}
	}
}

// toSnake converte "IconsGithub" -> "icons_github", "CPU" -> "cpu", "Icons1" -> "icons_1".
func toSnake(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			if i > 0 {
				prev := runes[i-1]
				next := rune(0)
				if i+1 < len(runes) {
					next = runes[i+1]
				}
				if unicode.IsLower(prev) || unicode.IsDigit(prev) ||
					(next != 0 && unicode.IsLower(next)) {
					b.WriteByte('_')
				}
			}
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ─────────────────────────────────────────────────────────────
// Structs tipadas (geradas a partir do emojis.json)
// ─────────────────────────────────────────────────────────────

type StaticEmojis struct {
	Add                       Emoji
	Hammer                    Emoji
	Minus                     Emoji
	ActionCheck               Emoji
	ActionHelp                Emoji
	ActionInfo                Emoji
	ActionWarning             Emoji
	ActionX                   Emoji
	Check                     Emoji
	Close                     Emoji
	ArrowDown                 Emoji
	ArrowLeft                 Emoji
	ArrowRefresh              Emoji
	ArrowRight                Emoji
	ArrowUp                   Emoji
	Back                      Emoji
	Next                      Emoji
	Instagram                 Emoji
	Linkedin                  Emoji
	Youtube                   Emoji
	BellDot                   Emoji
	BellMinus                 Emoji
	BellOff                   Emoji
	BellPlus                  Emoji
	Bell                      Emoji
	BookCheck                 Emoji
	BookMinus                 Emoji
	BookPlus                  Emoji
	BookX                     Emoji
	Book                      Emoji
	CalendarCog               Emoji
	CalendarDays              Emoji
	CalendarMinus             Emoji
	CalendarPlus              Emoji
	CameraOff                 Emoji
	Camera                    Emoji
	ClipboardCheck            Emoji
	ClipboardMinus            Emoji
	ClipboardPlus             Emoji
	ClipboardX                Emoji
	Clipboard                 Emoji
	ClockCheck                Emoji
	ClockMinus                Emoji
	ClockOff                  Emoji
	ClockPlus                 Emoji
	Clock                     Emoji
	CloudCog                  Emoji
	CloudDownload             Emoji
	CloudUpload               Emoji
	Cloud                     Emoji
	CodeBraces                Emoji
	CodeBrackets              Emoji
	CodeBug                   Emoji
	CodeFileBinary            Emoji
	CodeParentheses           Emoji
	CodeServerCog             Emoji
	CodeServerOff             Emoji
	CodeServer                Emoji
	CodeTerminal              Emoji
	CodeWindow                Emoji
	CodeWrench                Emoji
	DatabaseBackup            Emoji
	Database                  Emoji
	IconsBookmark             Emoji
	IconsBusy                 Emoji
	IconsCamera               Emoji
	IconsClouddown            Emoji
	IconsCode                 Emoji
	IconsControl              Emoji
	IconsDownarrow            Emoji
	IconsEducation            Emoji
	IconsFlag                 Emoji
	IconsFolder               Emoji
	IconsFword                Emoji
	IconsGames                Emoji
	IconsGif                  Emoji
	IconsGift                 Emoji
	IconsHeart                Emoji
	IconsHi                   Emoji
	IconsID                   Emoji
	IconsIdle                 Emoji
	IconsImage                Emoji
	IconsLeftarrow            Emoji
	IconsList                 Emoji
	IconsLoadingerror         Emoji
	IconsMessage              Emoji
	IconsMusic                Emoji
	IconsNotify               Emoji
	IconsOff                  Emoji
	IconsOffline              Emoji
	IconsOn                   Emoji
	IconsOnline               Emoji
	IconsOutage               Emoji
	IconsPremium              Emoji
	IconsQuestion             Emoji
	IconsQuotes               Emoji
	IconsRichpresence         Emoji
	IconsRules                Emoji
	IconsSlashcmd             Emoji
	IconsSpark                Emoji
	IconsSpeaker              Emoji
	IconsSpeakerlock          Emoji
	IconsSpeakerlow           Emoji
	IconsSpeakermute          Emoji
	IconsStickers             Emoji
	IconsStream               Emoji
	IconsTicket               Emoji
	IconsTilde                Emoji
	IconsTodolist             Emoji
	IconsUparrow              Emoji
	IconsUpdate               Emoji
	IconsView                 Emoji
	IconsVip                  Emoji
	DeviceLaptop              Emoji
	DevicePc                  Emoji
	DeviceSmartphone          Emoji
	DeviceTablet              Emoji
	Icons1                    Emoji
	IconsAddreactions         Emoji
	IconsAka                  Emoji
	IconsBehance              Emoji
	IconsBeta                 Emoji
	IconsBots                 Emoji
	IconsClean                Emoji
	IconsDefaultperms         Emoji
	IconsDiscordbotdev        Emoji
	IconsDiscordmod           Emoji
	IconsDiscordnitro         Emoji
	IconsDiscordpartner       Emoji
	IconsDiscordstaff         Emoji
	IconsDislike              Emoji
	IconsEarlysupporter       Emoji
	IconsFb                   Emoji
	IconsFigma                Emoji
	IconsFiles                Emoji
	IconsFriends              Emoji
	IconsGithub               Emoji
	IconsHoursglass           Emoji
	IconsHsbalance            Emoji
	IconsHsbravery            Emoji
	IconsHsbrilliance         Emoji
	IconsInstagram            Emoji
	IconsKicking              Emoji
	IconsKofi                 Emoji
	IconsLike                 Emoji
	IconsLocked               Emoji
	IconsLoop                 Emoji
	IconsMenu                 Emoji
	IconsMsvisualcode         Emoji
	IconsMusicstop            Emoji
	IconsNew                  Emoji
	IconsPartner              Emoji
	IconsPatreon              Emoji
	IconsPause                Emoji
	IconsPings                Emoji
	IconsPlay                 Emoji
	IconsQueue                Emoji
	IconsReddit               Emoji
	IconsServerpartner        Emoji
	IconsSerververified       Emoji
	IconsSnapchat             Emoji
	IconsSupportteam          Emoji
	IconsTwitter              Emoji
	IconsUnlock               Emoji
	IconsYoutube              Emoji
	IconsBanmembers           Emoji
	IconsChannelfollowed      Emoji
	IconsCreatecategory       Emoji
	IconsCreatechannel        Emoji
	IconsCreatechannels       Emoji
	IconsCreateemoji          Emoji
	IconsCreateintegration    Emoji
	IconsCreaterole           Emoji
	IconsCreatesticker        Emoji
	IconsCreatethread         Emoji
	IconsCreatewebhook        Emoji
	IconsDeletechannel        Emoji
	IconsDeleteemoji          Emoji
	IconsDeleteevent          Emoji
	IconsDeleteintegration    Emoji
	IconsDeleterole           Emoji
	IconsDeletesticker        Emoji
	IconsDeletethread         Emoji
	IconsDeletewebhook        Emoji
	IconsDisable              Emoji
	IconsDiscord              Emoji
	IconsEnable               Emoji
	IconsEndstage             Emoji
	IconsEnvelope             Emoji
	IconsGeneralinfo          Emoji
	IconsGrowth               Emoji
	IconsLinkadd              Emoji
	IconsLinkrevoke           Emoji
	IconsLinkupdate           Emoji
	IconsNotificationsettings Emoji
	IconsOauth2               Emoji
	IconsRoles                Emoji
	IconsScheduleevent        Emoji
	IconsServerinsight        Emoji
	IconsStartstage           Emoji
	IconsSwardx               Emoji
	IconsThreadchannel        Emoji
	IconsUnbanmember          Emoji
	IconsUpdatechannel        Emoji
	IconsUpdateemoji          Emoji
	IconsUpdateevent          Emoji
	IconsUpdateintegration    Emoji
	IconsUpdatemember         Emoji
	IconsUpdaterole           Emoji
	IconsUpdateserver         Emoji
	IconsUpdatestage          Emoji
	IconsUpdatesticker        Emoji
	IconsUpdatethread         Emoji
	IconsUpdatewebhook        Emoji
	Icons0                    Emoji
	Icons10                   Emoji
	Icons2                    Emoji
	Icons3                    Emoji
	Icons4                    Emoji
	Icons5                    Emoji
	Icons6                    Emoji
	Icons7                    Emoji
	Icons8                    Emoji
	Icons9                    Emoji
	IconsA                    Emoji
	IconsAmogus               Emoji
	IconsB                    Emoji
	IconsBday                 Emoji
	IconsBook                 Emoji
	IconsC                    Emoji
	IconsD                    Emoji
	IconsE                    Emoji
	IconsF                    Emoji
	IconsFingerprint          Emoji
	IconsG                    Emoji
	IconsGuardian             Emoji
	IconsH                    Emoji
	IconsHeHim                Emoji
	IconsI                    Emoji
	IconsJ                    Emoji
	IconsK                    Emoji
	IconsL                    Emoji
	IconsLibrary              Emoji
	IconsM                    Emoji
	IconsN                    Emoji
	IconsO                    Emoji
	IconsP                    Emoji
	IconsQ                    Emoji
	IconsR                    Emoji
	IconsS                    Emoji
	IconsSheHer               Emoji
	IconsStatsdown            Emoji
	IconsT                    Emoji
	IconsTada                 Emoji
	IconsTheyThem             Emoji
	IconsTranslate            Emoji
	IconsU                    Emoji
	IconsV                    Emoji
	IconsVpn                  Emoji
	IconsW                    Emoji
	IconsX                    Emoji
	IconsY                    Emoji
	IconsZ                    Emoji
	EgAddemoji                Emoji
	EgAddfile                 Emoji
	EgAddons                  Emoji
	EgAnnouncement            Emoji
	EgArt                     Emoji
	EgAsk                     Emoji
	EgBan                     Emoji
	EgBook                    Emoji
	EgBot                     Emoji
	EgCalender                Emoji
	EgCautions                Emoji
	EgChannels                Emoji
	EgCloud                   Emoji
	EgClouddownload           Emoji
	EgCross                   Emoji
	EgDevelopers              Emoji
	EgDiscovery               Emoji
	EgDownarrow               Emoji
	EgEmojis                  Emoji
	EgExcl                    Emoji
	EgFemale                  Emoji
	EgFiles                   Emoji
	EgFire                    Emoji
	EgGift                    Emoji
	EgGlobe                   Emoji
	EgHammer                  Emoji
	EgHeart                   Emoji
	EgHome                    Emoji
	EgHourclock               Emoji
	EgInbox                   Emoji
	EgLink                    Emoji
	EgLock                    Emoji
	EgMail                    Emoji
	EgMale                    Emoji
	EgMember                  Emoji
	EgMessage                 Emoji
	EgModadmin                Emoji
	EgMonitor                 Emoji
	EgMusic                   Emoji
	EgNetual                  Emoji
	EgNotification            Emoji
	EgOpenpage                Emoji
	EgPins                    Emoji
	EgPremium                 Emoji
	EgQuestion                Emoji
	EgRefresh                 Emoji
	EgRight                   Emoji
	EgSetting                 Emoji
	EgShield                  Emoji
	EgStar                    Emoji
	EgStop                    Emoji
	EgStudy                   Emoji
	EgSupport                 Emoji
	EgThumbdown               Emoji
	EgThumbup                 Emoji
	EgTicket                  Emoji
	EgTools                   Emoji
	EgTrans                   Emoji
	EgUnlock                  Emoji
	EgUparrow                 Emoji
	EgUpleft                  Emoji
	EgUpload                  Emoji
	EgUpright                 Emoji
	EgVideo                   Emoji
	EgWave                    Emoji
	EgWrench                  Emoji
	EgWrong                   Emoji
	Iconslogo                 Emoji
	IconsActivedevbadge       Emoji
	IconsActivities           Emoji
	IconsAdventcalendar       Emoji
	IconsAnnounce             Emoji
	IconsArchive              Emoji
	IconsAudiodisable         Emoji
	IconsAudioenable          Emoji
	IconsAward                Emoji
	IconsAwardcup             Emoji
	IconsBackforward          Emoji
	IconsBadping              Emoji
	IconsBan                  Emoji
	IconsBank                 Emoji
	IconsBeta1                Emoji
	IconsBeta1A               Emoji
	IconsBeta2                Emoji
	IconsBeta2A               Emoji
	IconsBirdman              Emoji
	IconsBox                  Emoji
	IconsBright               Emoji
	IconsBugs                 Emoji
	IconsBulb                 Emoji
	IconsCalendar1            Emoji
	IconsCallconnect          Emoji
	IconsCalldecline          Emoji
	IconsCalldisconnect       Emoji
	IconsChannel              Emoji
	IconsClock                Emoji
	IconsCoin                 Emoji
	IconsColorboostnitro      Emoji
	IconsColornitro           Emoji
	IconsColorserverpartner   Emoji
	IconsColorserververified  Emoji
	IconsColorstaff           Emoji
	IconsConnect              Emoji
	IconsCorrect              Emoji
	IconsCreditcard           Emoji
	IconsCustomstaff          Emoji
	IconsDac                  Emoji
	IconsDblurple             Emoji
	IconsDelete               Emoji
	IconsDfuchsia             Emoji
	IconsDgreen               Emoji
	IconsDiscover             Emoji
	IconsDjoin                Emoji
	IconsDleave               Emoji
	IconsDollar               Emoji
	IconsDownload             Emoji
	IconsDownvote             Emoji
	IconsDred                 Emoji
	IconsDwhite               Emoji
	IconsDyellow              Emoji
	IconsEdit                 Emoji
	IconsEmojiguardian        Emoji
	IconsEventcolour          Emoji
	IconsExclamation          Emoji
	IconsFile                 Emoji
	IconsFire                 Emoji
	IconsForum                Emoji
	IconsForumlocked          Emoji
	IconsForumnfsw            Emoji
	IconsFrontforward         Emoji
	IconsGitbranch            Emoji
	IconsGitcommit            Emoji
	IconsGitmerge             Emoji
	IconsGitpullrequest       Emoji
	IconsGlobe                Emoji
	IconsGoodping             Emoji
	IconsHammer               Emoji
	IconsHeadphone            Emoji
	IconsHeadphonedeafen      Emoji
	IconsHyphen               Emoji
	IconsIdelping             Emoji
	IconsIllustrator          Emoji
	IconsInfo                 Emoji
	IconsInvite               Emoji
	IconsJoin                 Emoji
	IconsKick                 Emoji
	IconsLeave                Emoji
	IconsLink                 Emoji
	IconsLinked               Emoji
	IconsLive                 Emoji
	IconsLoading              Emoji
	IconsMagicwand            Emoji
	IconsMashroomman          Emoji
	IconsMentalhealth         Emoji
	IconsMicmute              Emoji
	IconsMonitor              Emoji
	IconsNew1                 Emoji
	IconsNew1A                Emoji
	IconsNew2                 Emoji
	IconsNew2A                Emoji
	IconsNews1                Emoji
	IconsNews2                Emoji
	IconsNight                Emoji
	IconsNitro                Emoji
	IconsNitroboost           Emoji
	IconsOwner                Emoji
	IconsPaintpadbrush        Emoji
	IconsPaypal               Emoji
	IconsPen                  Emoji
	IconsPeople               Emoji
	IconsPerson               Emoji
	IconsPhotoshop            Emoji
	IconsPin                  Emoji
	IconsPing                 Emoji
	IconsPlant                Emoji
	IconsPlus                 Emoji
	IconsPodcast              Emoji
	IconsPremiumchannel       Emoji
	IconsReminder             Emoji
	IconsRepeat               Emoji
	IconsRepeatonce           Emoji
	IconsReply                Emoji
	IconsRightarrow           Emoji
	IconsSaturn               Emoji
	IconsScreenshare          Emoji
	IconsSearch               Emoji
	IconsSentry               Emoji
	IconsServermute           Emoji
	IconsSettings             Emoji
	IconsShare                Emoji
	IconsShine1               Emoji
	IconsShine2               Emoji
	IconsShine3               Emoji
	IconsShuffle              Emoji
	IconsSplash               Emoji
	IconsSpotify              Emoji
	IconsStageleave           Emoji
	IconsStagelocked          Emoji
	IconsStagemoderator       Emoji
	IconsStagemoveaudience    Emoji
	IconsStagemovespeaker     Emoji
	IconsStagerequesttospeak  Emoji
	IconsStagerequesttospeaklist Emoji
	IconsStar                 Emoji
	IconsStore                Emoji
	IconsSupportscommandsbadge Emoji
	IconsText1                Emoji
	IconsText2                Emoji
	IconsText3                Emoji
	IconsText4                Emoji
	IconsText5                Emoji
	IconsText6                Emoji
	IconsTimeout              Emoji
	IconsTopgg                Emoji
	IconsTransferownership    Emoji
	IconsUpdate1              Emoji
	IconsUpdate2              Emoji
	IconsUpvote               Emoji
	IconsVerified             Emoji
	IconsVideo                Emoji
	IconsWrong                Emoji
	IconsWumpus               Emoji
	IconsXmarkwhite           Emoji
	EyeOff                    Emoji
	Eye                       Emoji
	Icons18                   Emoji
	IconsBigender             Emoji
	IconsCalender             Emoji
	IconsCalenderdate         Emoji
	IconsCmd                  Emoji
	IconsDiscordjs            Emoji
	IconsFemale               Emoji
	IconsGay                  Emoji
	IconsGender               Emoji
	IconsHetero               Emoji
	IconsJpg                  Emoji
	IconsJs                   Emoji
	IconsLesbian              Emoji
	IconsMale                 Emoji
	IconsModerationhig        Emoji
	IconsModerationhighest    Emoji
	IconsModerationlow        Emoji
	IconsModerationmedium     Emoji
	IconsModerationnone       Emoji
	IconsNodejs               Emoji
	IconsPng                  Emoji
	IconsRadmins              Emoji
	IconsRartists             Emoji
	IconsRboosters            Emoji
	IconsRbots                Emoji
	IconsRcamera              Emoji
	IconsRdevelopers          Emoji
	IconsRevents              Emoji
	IconsRfire                Emoji
	IconsRguardians           Emoji
	IconsRhelpers             Emoji
	IconsRmembers             Emoji
	IconsRmods                Emoji
	IconsRowner               Emoji
	IconsRpodcast             Emoji
	IconsRsdonator            Emoji
	IconsRspartner            Emoji
	IconsRsstaffs             Emoji
	IconsRstaff               Emoji
	IconsRverification        Emoji
	IconsRverified            Emoji
	IconsRvip                 Emoji
	IconsSnowflake            Emoji
	IconsTiktok               Emoji
	IconsTransgender          Emoji
	IconsTwitch               Emoji
	IconsVklogo               Emoji
	IconsWarning              Emoji
	IconsWave                 Emoji
	IconsWebp                 Emoji
	FileArchive               Emoji
	FileCheck                 Emoji
	FileCog                   Emoji
	FileFiles                 Emoji
	FileMinus                 Emoji
	FilePlus                  Emoji
	FileX                     Emoji
	File                      Emoji
	CPU                       Emoji
	RAM                       Emoji
	Ssd                       Emoji
	Wifi                      Emoji
	FolderArchive             Emoji
	FolderCheck               Emoji
	FolderFolders             Emoji
	FolderMinus               Emoji
	FolderPlus                Emoji
	FolderX                   Emoji
	Folder                    Emoji
	HeadphoneOff              Emoji
	Headphone                 Emoji
	ImageDownload             Emoji
	ImageMinus                Emoji
	ImageOff                  Emoji
	ImagePlus                 Emoji
	ImageUpload               Emoji
	Image                     Emoji
	LockUnlock                Emoji
	Lock                      Emoji
	MailCheck                 Emoji
	MailMinus                 Emoji
	MailPlus                  Emoji
	MailX                     Emoji
	Mail                      Emoji
	MicOff                    Emoji
	Mic                       Emoji
	PhoneOff                  Emoji
	Phone                     Emoji
	Home                      Emoji
	ID                        Emoji
	List                      Emoji
	OtherBrush                Emoji
	OtherCable                Emoji
	OtherCrown                Emoji
	OtherDollar               Emoji
	OtherEarth                Emoji
	OtherGauge                Emoji
	OtherGear                 Emoji
	OtherGraduation           Emoji
	OtherHeart                Emoji
	OtherHome                 Emoji
	OtherSaveOff              Emoji
	OtherSave                 Emoji
	OtherText                 Emoji
	OtherTranslate            Emoji
	OtherTrash                Emoji
	OtherTruck                Emoji
	Refresh                   Emoji
	Pause                     Emoji
	Resume                    Emoji
	Stop                      Emoji
	View                      Emoji
	ShieldCheck               Emoji
	ShieldMinus               Emoji
	ShieldOff                 Emoji
	ShieldPlus                Emoji
	ShieldX                   Emoji
	Shield                    Emoji
	TagTags                   Emoji
	Tag                       Emoji
	TicketCheck               Emoji
	TicketMinus               Emoji
	TicketPlus                Emoji
	TicketTickets             Emoji
	TicketX                   Emoji
	Ticket                    Emoji
	UserCheck                 Emoji
	UserCog                   Emoji
	UserMinus                 Emoji
	UserPlus                  Emoji
	UserUsers                 Emoji
	UserX                     Emoji
	User                      Emoji
	TimerOff                  Emoji
	TimerReset                Emoji
	Timer                     Emoji
}

type AnimatedEmojis struct {
	Boost     Emoji
	IconsLogo Emoji
}