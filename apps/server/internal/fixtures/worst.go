package fixtures

import (
	"fmt"
	"strings"
	"time"

	"github.com/zakiego/palui/apps/server/internal/db"
	"github.com/zakiego/palui/apps/server/internal/jsonx"
	"github.com/zakiego/palui/apps/server/internal/proactive"
	"github.com/zakiego/palui/apps/server/internal/settings"
	"github.com/zakiego/palui/apps/server/internal/strx"
)

// worst.ts: the realistic worst case for every value the dashboard renders.
// Each string is either something a real person or channel produces (a long
// hyphenated name, a JID, a pasted URL, a stack trace) or sits at the limit
// the dashboard's own validation accepts. Nothing here is random filler: if a
// row looks broken, a real owner can get there too.
//
// The different failures are spread across the first rows of each list, the
// way real data mixes them, instead of stacked into one row.

// Limits the dashboard enforces (the zod schemas in src/lib/fns). A value
// that claims to be "at the limit" is checked against it, so the fixture
// can't drift past what the forms accept.
var limits = struct {
	flowName, flowDescription, flowSteps, flowTriggers, flowError, agentName, agentSlug, attachmentTitle, attachmentDescription, attachmentFilename,
	connectorLabel, connectorID, jobName, rrule, reminderText, contactName, outboundText, contactNote, hookName, model, persona, webMessage,
	toolName, approvalArgs, toolResult, statusDetail, jobResult, instructionTitle, instructionBody, preferenceKey, preferenceValue, botUsername,
	commandName, commandDescription, commandPrompt, memberName, memberAccounts int
}{80, 200, 40, 8, 300, 40, 24, 200, 1000, 200, 80, 63, 80, 300, 500, 60, 2000, 200, 60, 120, 8000, 8000, 64, 300, 500, 300, 500, 80, 1000, 40, 300, 32,
	32, 120, 4000, 60, 5}

const (
	worstLongURL    = "https://example.com/workspaces/northwind-industries-holdings/projects/q3-launch/docs/9f8e7d6c5b4a?tab=comments&filter=unresolved&sort=newest"
	worstEmail      = "bartholomew.fitzgerald@northwind-industries-holdings.example.com"
	worstPastedBlob = "iVBORw0KGgoAAAANSUhEUgAAAoAAAAHgCAYAAAA10dzkAAAACXBIWXMAAAsTAAALEwEAmpwYAAAAB3RJTUUH6AsLBAUNq0p8bwAAIABJREFUeJzs3XmYXFWd//H3ube6es2+dxKykLCEsIQl7CCLgCIqKuKCOm7jMuo4zjg6zvxmxnFmdHTUcR03VFxQEVBAZBVkX8KSQBISsu9Jd5LudHe6q+qe3x9V3el0upPuTnVXdefzep5+uurWrVun7r1V93vP8j0G"
	worstParagraph  = "Tolong cek lagi angka penjualan bulan ini dibandingkan bulan lalu, terutama untuk unit rumah tipe 36 di Malang dan Sidoarjo. Kalau ada selisih lebih dari lima persen, catat penyebabnya dan kirim ringkasannya ke grup sebelum rapat Senin pagi. "
	worstModelLong  = "accounts/fireworks/models/llama-v3p3-70b-instruct-turbo-preview-0925-extended-context-128k-northwind-finetune-2026-11"
	worstTZLong     = "America/North_Dakota/New_Salem"
	worstToolLong   = "mcp-northwind-kb__search_internal_knowledge_base_by_department_x"
	worstRemoved    = "chat_0mhremoved0000000000"
	// "Q3 Board Deck <em dash> FINAL (revised) v12 [approved by legal].pdf"
	worstDeck = "Q3 Board Deck — FINAL (revised) v12 [approved by legal].pdf"
)

var worstStack = strings.Join([]string{
	"TypeError: Cannot read properties of undefined (reading 'accessToken')",
	"    at refreshGoogleToken (file:///app/packages/connectors/src/gcal/runtime.ts:142:31)",
	"    at async Object.start (file:///app/packages/connectors/src/gcal/runtime.ts:61:5)",
	"    at async Supervisor.startConnector (file:///app/apps/runtime/src/supervisor.ts:233:9)",
	"    at async Supervisor.reconcile (file:///app/apps/runtime/src/supervisor.ts:188:7)",
	"    at async Timeout._onTimeout (file:///app/apps/runtime/src/main.ts:97:5)",
}, "\n")

var worstStackFirst = strings.SplitN(worstStack, "\n", 2)[0]

func joinInts(from, to, step int) string {
	var parts []string
	for i := from; i < to; i += step {
		parts = append(parts, fmt.Sprint(i))
	}
	return strings.Join(parts, ",")
}

var worstRRuleLong = "FREQ=MINUTELY;INTERVAL=5;BYHOUR=" + joinInts(0, 24, 1) + ";BYMINUTE=" + joinInts(0, 60, 5) + ";BYDAY=MO,TU,WE,TH,FR,SA,SU;BYMONTH=" + joinInts(1, 13, 1) + ";BYMONTHDAY=" + joinInts(1, 32, 1)

var worstMarkdownStress = strings.Join([]string{
	"# Rekap Q3 (heading yang tidak didukung)",
	"",
	"| Kabupaten | Deal masuk | Survei | Closing | Catatan |",
	"| --- | --- | --- | --- | --- |",
	"| Malang | 1,284 | 97 | 12 | menunggu KPR |",
	"| Probolinggo | 0 | 0 | 0 | belum ada agen |",
	"",
	"Gambar yang kamu tempel tadi: `" + worstPastedBlob + "`",
	"",
	"1. **Langkah pertama** yang cukup panjang sampai harus turun ke baris kedua bahkan di layar lebar, supaya kelihatan apakah nomor dan teksnya tetap sejajar",
	"   - sub-poin a",
	"   - sub-poin b dengan `kode inline`",
	"2. *Langkah kedua*",
	"",
	"```",
	`curl -sS -X POST "` + worstLongURL + `" -H "authorization: Bearer $NORTHWIND_TOKEN" -H "content-type: application/json" --data '{"stage":"masuk","week":"2026-W46","agents":["malang","sidoarjo","batu"]}'`,
	"```",
	"",
	"Selengkapnya di " + worstLongURL + " atau [buka dokumen " + worstDeck + "](" + worstLongURL + ").",
	"",
	"Teks mentah yang harus tampil apa adanya: <script>alert(1)</script> &amp; <b>tebal</b> ![gambar](https://example.com/x.png)",
}, "\n")

func utcMs(y int, m time.Month, d, h, min int) int64 {
	return time.Date(y, m, d, h, min, 0, 0, time.UTC).UnixMilli()
}

func worst(k *Kit) {
	now := k.Now
	L := limits
	sec := func(kv ...string) [][2]string {
		var out [][2]string
		for i := 0; i < len(kv); i += 2 {
			out = append(out, [2]string{kv[i], kv[i+1]})
		}
		return out
	}
	none := ChatOpts{}

	// --- settings: translated chrome, every list at its maximum ------------------
	k.Setting("uiLanguage", "id")
	k.Setting("language", "id")
	k.Setting("timezone", worstTZLong)
	k.Setting("persona", fill(settings.DefaultPersona+"\nSelalu sebut sumber data, tanggal pengambilan, dan zona waktunya. Jangan pernah menghapus apa pun tanpa persetujuan.\n\n", L.persona))
	k.Setting("fallbackChannel", "none")
	k.Setting("budgets", js(`{"maxSteps":50,"turnTimeoutMs":600000,"maxTools":128,"dailyTokenCap":100000000,"maxRunsPerHour":1000}`))
	sixSteps := func() []any {
		return []any{
			// A connector that was removed after the chain was saved: openrouter.
			obj("connectorId", "cliproxy", "model", within(worstModelLong, L.model), "effort", "xhigh"),
			obj("connectorId", "gateway-litellm", "model", "claude-sonnet-4-6", "effort", "none"),
			obj("connectorId", "openrouter", "model", "anthropic/claude-opus-4.1:thinking"),
			obj("connectorId", "cliproxy", "model", "gemini-2.5-flash-preview-with-a-long-model-id"),
			obj("connectorId", "gateway-litellm", "model", "o"),
			obj("connectorId", "cliproxy", "model", "claude-haiku-4-5-20251001"),
		}
	}
	k.Setting("modelRoles", obj("default", sixSteps(), "fast", []any{obj("connectorId", "openrouter", "model", "x")}, "vision", sixSteps()))

	// --- connectors: every status, the badges that stack, labels of every shape --
	k.Connector("telegram", "telegram", ConnectorOpts{Status: "on", Secrets: sec("botToken", "123456789:AAbbccddeeffgghhiijjkkllmmnnooppqqrr")})
	k.Connector("whatsapp", "whatsapp", ConnectorOpts{Status: "error", Detail: ptr(within(
		"Connection closed (440): another session took over this linked device (session 6281234567890123:47@s.whatsapp.net, ref 2@k8ZbQ1vE0mYxN3pLr7sTqUwVcXyAaBbCcDdEeFfGgHhIiJjKk==), so Palui paused instead of fighting it. Unlink the old device in WhatsApp > Linked devices, then pair again.",
		L.statusDetail))})
	k.Connector("web", "web", ConnectorOpts{Status: "on"})
	k.Connector("cliproxy", "cliproxy", ConnectorOpts{Status: "on", Secrets: sec("apiKey", "sk-cliproxy-0123456789abcdef")})
	// Enabled but paused: the owner wants it on and it isn't, so it needs attention.
	k.Connector("gateway-litellm", "gateway", ConnectorOpts{Config: obj("baseUrl", "https://llm.example.com"), Status: "paused", Enabled: ptr(true), Detail: ptr("Paused by the daily token cap (100,000,000 of 100,000,000 used)"), Secrets: sec("apiKey", "sk-gateway-0123456789abcdef")})
	k.Connector("recall", "recall", ConnectorOpts{Status: "connecting", Secrets: sec("apiKey", "rcl_0123456789a91f")})
	k.Connector(within("mcp-northwind-industries-holdings-internal-knowledge-base-prod", L.connectorID), "mcp", ConnectorOpts{
		Label:  ptr(within("Northwind Industries Holdings internal knowledge base (production, read-only)", L.connectorLabel)),
		Status: "error",
		Trust:  ptr("external"),
		Detail: ptr("401 Unauthorized from " + worstLongURL),
		Config: obj("url", worstLongURL),
	})
	k.Connector("mcp-j", "mcp", ConnectorOpts{Label: ptr("J"), Status: "on", Config: obj("url", "https://j.example.com/mcp")})
	k.Connector("mcp-files", "mcp", ConnectorOpts{Label: ptr("خادم الملفات المشتركة"), Status: "on", Trust: ptr("external"), Config: obj("url", "https://files.example.com/mcp", "noPrivateData", true)})
	k.Connector("mcp-fox", "mcp", ConnectorOpts{Label: ptr("🦊"), Status: "paused", Config: obj("url", "https://fox.example.com/mcp")})
	// A label with no break opportunity: someone pasted the host as the name.
	k.Connector("mcp-host", "mcp", ConnectorOpts{Label: ptr(within("mcp.internal.northwind-industries-holdings.example.com/v2/sse", L.connectorLabel)), Status: "on", Config: obj("url", "https://mcp.internal.northwind-industries-holdings.example.com/v2/sse", "noPrivateData", true)})
	k.Connector("mcp-rnd", "mcp", ConnectorOpts{Label: ptr(`<b>R&D</b> **beta** &amp; "quotes"`), Status: "on", Config: obj("url", "https://rnd.example.com/mcp")})
	k.Connector("mcp-de", "mcp", ConnectorOpts{Label: ptr("Benachrichtigungseinstellungen"), Status: "connecting", Config: obj("url", "https://de.example.com/mcp")})
	k.Connector("mcp-notion", "mcp", ConnectorOpts{Label: ptr("Notion"), Status: "on", Config: obj("url", "https://notion.example.com/mcp")})
	// Same label as the one above: only the id tells them apart.
	k.Connector("mcp-notion-2", "mcp", ConnectorOpts{Label: ptr("Notion"), Status: "error", Detail: ptr("ECONNREFUSED 127.0.0.1:8931"), Config: obj("url", "http://127.0.0.1:8931/mcp")})
	k.Connector("mcp-vn", "mcp", ConnectorOpts{Label: ptr("Đặng Thị Ngọc Hân: lịch làm việc"), Status: "on", Config: obj("url", "https://vn.example.com/mcp")})
	k.Connector("mcp-linear", "mcp", ConnectorOpts{Label: ptr("Linear"), Status: "on", Trust: ptr("external"), Config: obj("url", "https://mcp.linear.app/mcp")})
	k.Connector("mcp-northwind", "mcp", ConnectorOpts{Label: ptr("Northwind"), Status: "on", Config: obj("url", "https://northwind.example.com/api/mcp/")})
	k.Connector("mcp-ledger", "mcp", ConnectorOpts{Label: ptr("Ledger"), Status: "paused", Config: obj("url", "https://ledger.example.com/mcp")})
	// One tool classified, the rest still on the server's suggestions.
	k.Connector("mcp-tasks", "mcp", ConnectorOpts{Label: ptr("Task Board"), Status: "on", Config: obj("url", "https://todo.example.com/api/mcp", "toolPrefs", obj("disk_free", obj("enabled", true, "class", "read")))})
	k.Connector("gcal", "gcal", ConnectorOpts{Status: "not_set_up"})
	k.Connector("t3code", "t3code", ConnectorOpts{
		Status:  "error",
		Detail:  ptr("T3 Code rejected Palui's token (it lasts 30 days). On the Mac, run t3 auth pairing create --ttl 10m and paste the new code in this connector."),
		Secrets: sec("pairingCode", "0123456789abcdefghijklmnopqrstuv"),
		Config:  obj("url", "http://host.docker.internal:3773", "baseRef", "release/2026-11-northwind-industries-holdings-hotfix", "model", "claudeAgent/claude-opus-5-5"),
	})
	k.Connector("reminders", "reminders", ConnectorOpts{Status: "on"})
	k.Connector("jobs", "jobs", ConnectorOpts{Status: "on"})
	k.Connector("flows", "flows", ConnectorOpts{Status: "error", Detail: ptr("5 flows failing, 1 waiting for approval, 3 sources that couldn't be read today: the longest status a skill can report")})
	for _, t := range []string{"chats", "webfetch", "attachments"} {
		k.Connector(t, t, ConnectorOpts{Status: "on"})
	}
	k.Connector("voice", "voice", ConnectorOpts{Status: "not_set_up"})
	for _, t := range []string{"hooks", "notes", "settings"} {
		k.Connector(t, t, ConnectorOpts{Status: "on"})
	}
	k.Connector("remote-mcp", "remote-mcp", ConnectorOpts{Status: "paused"})

	// --- owner notes: at the limits, a URL that never breaks, mixed scripts -------
	k.Instruction(Instruction{
		Title:     within("Jadwal sholat untuk kota default, atau koordinat kalau sedang di luar Indonesia", L.instructionTitle),
		Body:      fill("Untuk pertanyaan jadwal sholat, pakai tools mcp-jadwal-sholat. Kalau server itu mati, pakai https://sholat.example.com/api/v1/jadwal?kota=surabaya&tanggal=2026-11-11&format=json&metode=kemenag lewat web fetch.\n\n", L.instructionBody),
		CreatedAt: ptr(now - 40*D),
	})
	k.Instruction(Instruction{Title: "J", Body: "Selalu jawab singkat.", CreatedAt: ptr(now - 2*D)})
	k.Instruction(Instruction{Title: "خادم الملفات: الملخص اليومي", Body: "Ringkas file baru di server berkas setiap pagi.", Enabled: ptr(false), CreatedAt: ptr(now - D)})
	k.Preference(within("default_city_when_travelling_outside_jtm", L.preferenceKey), "Surabaya")
	k.Preference("home_coordinates", within(fill("-3.3194374, 114.5907765; ", L.preferenceValue), L.preferenceValue))
	k.Preference("x", "y")
	k.Preference("nama_panggilan", "Đặng Thị Ngọc Hân 🌴")

	// --- chats: names of every shape, and every age a "last message" can have ----
	web := k.WebChat()
	say := func(chat db.Chat, text string, at int64) { k.Message(chat, "user", text, at) }
	sayAs := func(chat db.Chat, text string, at int64, role string) { k.Message(chat, role, text, at) }

	aleksandra := k.Chat("whatsapp", "48600123456@s.whatsapp.net", "Aleksandra Wiśniewska-Kowalczyk", ChatOpts{AckEmoji: "👨‍👩‍👧‍👦"})
	say(aleksandra, worstLongURL, now-10_000)

	// A phone with the wrong clock: the newest message is from the future.
	jo := k.Chat("telegram", "1000000001", "Jo", none)
	say(jo, "ok", now+2*H)

	family := k.Chat("telegram", "-1001234567890", "Keluarga Besar Bani H. Abdul Karim Hasan 👨‍👩‍👧‍👦 Surabaya, Sidoarjo, Malang, Batu (arisan, haul, dan info acara)", ChatOpts{Kind: "group", ReplyMode: "all"})
	// Seven characters, then emoji: the list's 140-character preview cut lands in the middle of one.
	say(family, "Wkwkwk "+strings.Repeat("😂", 80), now-50_000)

	// --- agents (PLAN 19): a name and slug at the limit, a cap already hit, guests in a group ---
	// Its own bot, with the longest username Telegram allows.
	k.Connector("tgbot-arisan", "tgbot", ConnectorOpts{Label: ptr("Arisan bot"), Status: "on", Config: obj("botUsername", within("koordinator_arisan_haul_bani_bot", L.botUsername)), Secrets: sec("botToken", "123456789:AAbbccddeeffgghhiijjkkllmmnnooppqqrs")})
	// A printer with the longest label and an error naming its whole queue URL.
	k.Connector("printer-meeting-room", "printer", ConnectorOpts{
		Label:  ptr(within("Meeting room printer, second floor, main building (color, A4 and A3)", L.connectorLabel)),
		Status: "error",
		Detail: ptr("Can't reach the printer at ipp://host.docker.internal:631/printers/Meeting_Room_Second_Floor_Color_Laser. Check the URL, and that the Mac and CUPS are up."),
		Config: obj("url", "ipp://host.docker.internal:631/printers/Meeting_Room_Second_Floor_Color_Laser"),
	})
	// A WhatsApp inbox someone unlinked from the phone, with the longest label.
	k.Connector("wa-inbox-pribadi", "wa-inbox", ConnectorOpts{
		Label:  ptr(within("WhatsApp pribadi (nomor lama, dipakai buat keluarga dan klien)", L.connectorLabel)),
		Status: "error",
		Trust:  ptr("external"),
		Detail: ptr("unlinked"),
		Config: obj("pairPhone", "+62 812 3456 7890", "linkedNumber", "6281234567890"),
	})
	// A calendar feed with the longest label, the owner's addresses at their
	// limit, and the error a reset link gives.
	k.Connector("ics-keluarga", "ics", ConnectorOpts{
		Label:   ptr(within("Kalender keluarga besar Bani H. Abdul Karim Hasan (arisan, haul)", L.connectorLabel)),
		Status:  "error",
		Trust:   ptr("external"),
		Detail:  ptr("https://p118-caldav.icloud.com/… answered 404. The link may have been reset: copy the secret iCal address again."),
		Config:  obj("emails", within("bartholomew.fitzgerald-montgomery@northwind-industries-holdings.example.com, "+worstEmail, 500)),
		Secrets: sec("url", "webcal://p118-caldav.icloud.com/published/2/MTIzNDU2Nzg5MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTIzNDU2Nzg5MDEyMzQ1Njc4OTA"),
	})
	var readContainers []string
	for i := 1; i <= 5; i++ {
		readContainers = append(readContainers, fmt.Sprintf("kb-arisan-keluarga-bani-abdul-karim-hasan-surabaya-catatan-%d", i))
	}
	arisan := k.Agent(Agent{
		Slug:        within("koordinator-arisan-haul-", L.agentSlug),
		Name:        within("Koordinator Arisan & Haul Bani Abdurrahm", L.agentName),
		Persona:     fill("Kamu koordinator arisan keluarga. Catat siapa yang sudah bayar, ingatkan jadwal haul, dan jawab sopan dalam bahasa Jawa kalau ditanya pakai bahasa Jawa. ", L.persona),
		AvatarIcon:  ptr("chef-hat"),
		AvatarColor: ptr("violet"),
		// Allow-all on, one tool of every other kind, so the Tools tab shows each select value and both group counts,
		// plus a connector set to ask and a class set to off, so tools inherit from both levels.
		DailyTokenCap:   ptr[int64](250_000),
		TokensToday:     312_481,
		ToolPermissions: obj("allowAll", true, "tools", obj("mcp-files__restart_service", "ask", "mcp-files__send_email_to_a_customer_with_a_long_tool_name", "deny", "mcp-files__list_deals", "allow"), "connectors", obj("mcp-j", "ask"), "classes", obj("mcp-files:write", "deny")),
		RecallContainer: ptr("agent-arisan-keluarga-bani-abdul-karim-hasan-surabaya-2026"),
		// Five shared containers at 64 characters each (MAX_READ_CONTAINERS, RECALL_CONTAINER).
		RecallReadContainers: readContainers,
		RecallPerChat:        ptr(true),
		TranscribeVoice:      ptr(true),
		TelegramConnectorID:  ptr("tgbot-arisan"),
		// Its own six-step default chain (with the removed connector) and fast model; vision follows the global one.
		ModelRoles: obj("default", sixSteps(), "fast", []any{obj("connectorId", "gateway-litellm", "model", "claude-haiku-4-5-20251001")}),
	})
	// An uploaded photo: a small gradient PNG, the shape a browser-resized photo has.
	cs := k.Agent(Agent{Slug: "cs", Name: "CS", Persona: "Jawab pertanyaan pelanggan Northwind.", GuestTools: "none", AvatarImage: ptr(GradientAvatar48())})
	k.Assign(family, arisan, true)
	// Members (PLAN 19.4), made-up people and numbers. A name at the limit
	// mixing scripts and an emoji, in two agents, with the most accounts: a
	// phone with a learned LID, a LID only, a 20-digit Telegram id and two
	// more numbers.
	worstAccounts := []MemberAccount{
		{Channel: "whatsapp", ExternalID: "6281200000011@s.whatsapp.net", AltID: ptr("100000000000011@lid")},
		{Channel: "whatsapp", ExternalID: "100000000000012@lid", DisplayName: ptr("Nurul 🧕🏽")},
		{Channel: "telegram", ExternalID: "12345678901234567890"},
		{Channel: "whatsapp", ExternalID: "6281200000013@s.whatsapp.net"},
		{Channel: "whatsapp", ExternalID: "447700900013@s.whatsapp.net"},
	}
	if len(worstAccounts) > L.memberAccounts {
		panic(fixtureErr{fmt.Errorf("%d member accounts, over the limit of %d", len(worstAccounts), L.memberAccounts)})
	}
	nurul := k.Member(Member{Name: within("Nurul Hidayah binti H. Abdul Gani نور الهداية 🧕🏽 Bendahara", L.memberName), Accounts: worstAccounts, Agents: []string{arisan, cs}})
	// One letter, one account: the guest who asks in the family group below,
	// so the people list has to leave out someone who is already a member.
	k.Member(Member{Name: "M", Accounts: []MemberAccount{{Channel: "telegram", ExternalID: "1000000099"}}, Agents: []string{arisan}})
	// In CS only: arisan's page offers them under members of other agents.
	k.Member(Member{Name: "Admin Gudang", Accounts: []MemberAccount{{Channel: "whatsapp", ExternalID: "6281200000014@s.whatsapp.net"}}, Agents: []string{cs}})
	// Agent-scoped MCP: one owned by the agent with the longest name, one by CS,
	// and one whose owner was deleted (serves nobody).
	k.OwnConnector("mcp-files", arisan)
	k.OwnConnector("mcp-northwind", cs)
	k.OwnConnector("mcp-ledger", "agt_deleted")
	// Every agent but the default, plus one deleted since.
	k.ShareConnector("mcp-linear", arisan, cs, "agt_deleted")
	// The agent page (/agents/<slug>): instructions at the limits, and (below)
	// a chat with no title and a chat it no longer answers in.
	k.Instruction(Instruction{
		AgentID:   &arisan,
		Title:     within("Rekap setoran arisan tiap tanggal 25, urut dari yang paling lama belum bayar ya.", L.instructionTitle),
		Body:      fill("Kalau ada yang tanya siapa yang belum bayar, sebut nama dan jumlahnya, jangan sebut nomor HP. Daftar lengkap ada di https://docs.google.com/spreadsheets/d/1AbCdEfGhIjKlMnOpQrStUvWxYz0123456789_arisan_bani_abdul_karim/edit#gid=0 dan jangan dibagikan ke grup. ", L.instructionBody),
		CreatedAt: ptr(now - 20*D),
	})
	k.Instruction(Instruction{AgentID: &arisan, Title: "Haul", Body: "Haul tahun ini hari Ahad.", Enabled: ptr(false), CreatedAt: ptr(now - 3*D)})
	// Custom commands: every limit at once on one agent's command, a global one
	// with the same name, and a one-letter one with no description that's off.
	k.CustomCommand(CustomCommand{
		AgentID:      &arisan,
		Name:         within("rekap-setoran-arisan-bani-abdurr", L.commandName),
		Description:  within(fill("Rekap setoran arisan bulan ini, urut dari yang paling lama belum bayar, lalu kirim ke grup keluarga. ", L.commandDescription), L.commandDescription),
		Prompt:       fill("Buat rekap setoran arisan dari https://docs.google.com/spreadsheets/d/1AbCdEfGhIjKlMnOpQrStUvWxYz0123456789_arisan_bani_abdul_karim/edit#gid=0 untuk {{args}}. ", L.commandPrompt),
		AttachReport: true,
		CreatedAt:    ptr(now - 10*D),
	})
	k.CustomCommand(CustomCommand{Name: "rekap-setoran-arisan-bani-abdurr", Description: "Rekap untuk agent lain", Prompt: "Rekap setoran.", CreatedAt: ptr(now - 9*D)})
	k.CustomCommand(CustomCommand{Name: "x", Prompt: "خلاصة اليوم 🌴", Enabled: ptr(false), CreatedAt: ptr(now - D)})
	k.Message(family, "user", "@palui_bot siapa yang belum bayar arisan bulan ini?", now-40_000, MsgExtra{FromOwner: ptr(false), SenderName: ptr(ptr("Muhammad Fadhlurrahman Al-Farisi bin H. Abdul Karim Hasan")), SenderID: ptr("1000000099")})
	k.Message(family, "user", "؟", now-30_000, MsgExtra{FromOwner: ptr(false), SenderName: ptr[*string](nil), SenderID: ptr("1000000100")})

	// No title yet: the list falls back to the raw JID.
	// Auto-save on, keeping files forever.
	noTitleGroup := k.Chat("whatsapp", "120363041234567890123456@g.us", "", ChatOpts{Kind: "group", SaveMediaDays: ptr[int64](0)})
	k.Assign(noTitleGroup, arisan, true)
	sayAs(noTitleGroup, "**Rekap** minggu ini:\n\n1. *3 deal* masuk\n2. `bayar listrik` besok", now-59*MIN, "assistant")
	// Nurul may set chat rules for arisan; the members list shows the switch on.
	k.MemberRules(arisan, nurul)
	noTitleDm := k.Chat("whatsapp", "258431789012345678@lid", "", none)
	sayAs(noTitleDm, "", now-23*H, "assistant")

	single := k.Chat("whatsapp", "6281200000001@s.whatsapp.net", "J", none)
	say(single, "Line one\nLine two\nLine three", now-26*H)
	vietnamese := k.Chat("telegram", "1000000002", "Đặng Thị Ngọc Hân", none)
	say(vietnamese, "Ừ, được rồi. ก็ที่นี่ผู้ใหญ่ชี้ กตัญญูรู้คุณ", now-12*D)
	cjk := k.Chat("whatsapp", "8613800138000@s.whatsapp.net", "王秀英", ChatOpts{Ack: ptr(false)})
	say(cjk, "明天上午九点在办公室开会，请带上第三季度的销售报告和所有客户的联系方式，谢谢。", now-29*D)
	arabic := k.Chat("whatsapp", "966500000000@s.whatsapp.net", "نور الهدى عبد الرحمن", none)
	say(arabic, "مرحبا، هل يمكنك تذكيري باجتماع الغد الساعة 9؟ (Q3 report)", now-31*D)
	fox := k.Chat("telegram", "1000000003", "🦊 Fox", none)
	say(fox, "🦊", now-11*30*D)
	priya := k.Chat("whatsapp", "919800000000@s.whatsapp.net", "👩🏽‍💻 Priya", none)
	say(priya, worstEmail, now-3*365*D)
	// A channel that sent no timestamp: the row stores zero.
	sam := k.Chat("whatsapp", "6281200000002@s.whatsapp.net", "  Sam   Lee ", ChatOpts{CreatedAt: ptr[int64](0)})
	say(sam, "p", 0)
	christopher := k.Chat("telegram", "1000000004", "Christopher Alexander Montgomery III", none)
	say(christopher, fill(worstParagraph, 600), now-2*D)
	for i, channel := range []string{"whatsapp", "telegram", "whatsapp"} {
		budi := k.Chat(channel, fmt.Sprintf("budi-%d", i), "Budi", none)
		say(budi, "ok sip 👍", now-int64(3+i)*D)
	}
	script := k.Chat("telegram", "1000000005", "<script>alert(1)</script>", none)
	say(script, "<img src=x onerror=alert(1)> &amp; **bold**", now-6*D)
	twoLines := k.Chat("whatsapp", "6281200000003@s.whatsapp.net", "Line one\nLine two", none)
	say(twoLines, "y", now-7*D)
	handle := k.Chat("telegram", "1000000006", "@northwind_industries_support_bot", none)
	say(handle, "IMG_20250914_183022_HDR_portrait_edited_edited.HEIC", now-8*D)
	lower := k.Chat("whatsapp", "6281200000004@s.whatsapp.net", "dana", none)
	say(lower, worstDeck, now-9*D)
	irish := k.Chat("telegram", "1000000007", "Seán O'Brien-Ó Súilleabháin", none)
	say(irish, "9f8e7d6c-5b4a-4c3d-8e2f-1a0b9c8d7e6f", now-10*D)
	link := k.Chat("telegram", "-1009876543210", "t.me/northwind_industries_holdings_announcements_indonesia", ChatOpts{Kind: "group"})
	say(link, "first.last+billing-notifications@example.com", now-13*D)
	k.Assign(link, arisan, false)
	// A WhatsApp group the owner just added the bot to: off, no agent, one unanswered mention.
	fresh := k.Chat("whatsapp", "120363049876543210987654@g.us", "Anggaran Keluarga & Tabungan Bersama Bani Abdul Karim 2027", ChatOpts{Kind: "group", Allowed: ptr(false)})
	k.Message(fresh, "user", "Halo @Palui Agent", now-2*MIN)
	// Not on the WhatsApp allowlist, and a chat that has never had a message.
	k.Chat("whatsapp", "6281200000005@s.whatsapp.net", "Konstantin Oberhauser-Wettstein", ChatOpts{Allowed: ptr(false), CreatedAt: ptr(now - 14*D)})
	k.Chat("telegram", "1000000008", "María José de la Cruz y Fernández", ChatOpts{CreatedAt: ptr(now - 15*D)})

	// --- the web transcript: every message shape in one conversation -------------
	t := now - 3*H
	next := func() int64 { t += MIN; return t }

	promptAt := next()
	bigRun := k.Run(Run{ChatID: &web.ID, Trigger: "message", Model: ptr(within(worstModelLong, L.model)), TokensIn: ptr[int64](98_765_432), TokensOut: ptr[int64](1_234_567), TokensCached: ptr[int64](87_654_321), TokensCacheWrite: ptr[int64](9_876_543), Steps: ptr[int64](50), Status: "ok", StartedAt: t, Ms: ptr(3 * D)})
	// A one-letter prompt, linked to its run so the run page shows it.
	k.Message(web, "user", "p", promptAt, MsgExtra{RunID: &bigRun})
	toolStatuses := []string{"ok", "error", "denied", "pending"}
	toolClasses := []string{"read", "write", "destructive"}
	for i := int64(0); i < 30; i++ {
		connector := "reminders"
		if i%2 != 0 {
			connector = "mcp-northwind-industries-holdings-internal-knowledge-base-prod"
		}
		tool := "reminders__set_reminder"
		switch i % 5 {
		case 0:
			tool = within(worstToolLong, L.toolName)
		case 1:
			tool = "x__y"
		}
		// A pasted blob in the arguments: one string with no place to wrap.
		var args any = obj("text", "bayar listrik", "when", "besok 09:00")
		if i == 0 {
			args = obj("query", worstPastedBlob, "filters", obj("department", "Platform Infrastructure", "url", worstLongURL), "limit", 1284)
		} else if i == 2 {
			args = nil
		}
		var preview *string
		if i == 0 {
			preview = ptr(within(fill(`{"id":"doc_9f8e7d6c5b4a","title":"`+worstDeck+`","url":"`+worstLongURL+`"},`, L.toolResult), L.toolResult))
		} else if i%4 != 3 {
			preview = ptr("Besok, Rabu 11 Nov, 09.00 WITA")
		}
		var ms *int64
		switch i {
		case 0:
			ms = ptr[int64](3_723_000)
		case 1:
			ms = ptr[int64](0)
		case 2:
		default:
			ms = ptr(85 + i*400)
		}
		k.Tool(Tool{RunID: bigRun, ConnectorID: &connector, Tool: tool, Class: at(toolClasses, i), Args: args, ResultPreview: preview, Status: at(toolStatuses, i), Ms: ms, CreatedAt: t + i})
	}
	k.Message(web, "assistant", worstMarkdownStress, next(), MsgExtra{RunID: &bigRun})
	k.Message(web, "user", worstLongURL+" "+worstPastedBlob, next())
	// A run that only called tools and said nothing.
	k.Message(web, "assistant", "", next())
	k.Message(web, "user", fill(worstParagraph, L.webMessage), next())
	// The model's reply is stored whole; only the channel send is split at 4,096.
	k.Message(web, "assistant", fill(worstParagraph+"\n\n", 12_000), next())
	k.Message(web, "user", "مرحبا، هل يمكنك تذكيري باجتماع الغد الساعة 9؟ (Q3 report, room B-12)", next())
	k.Message(web, "assistant", "بالتأكيد. سأذكّرك غدًا الساعة 09:00 (Asia/Riyadh) باجتماع **Q3 report** في الغرفة B-12.", next())
	// A run that sent files with send_media: the longest file name and caption,
	// a voice note with no caption, and a send that gave up.
	k.Message(web, "user", "kirim gambar inhaler pakai spacer, sama jadwal imunisasinya", next())
	mediaAt := next()
	mediaRun := k.Run(Run{ChatID: &web.ID, Trigger: "message", Status: "ok", StartedAt: mediaAt})
	k.SentMedia(web, mediaRun, []SentMedia{
		{Kind: "image", MimeType: "image/png", Filename: within(fill("inhaler-dengan-spacer-untuk-anak-cara-pakai-yang-benar-", L.attachmentFilename-4), L.attachmentFilename-4) + ".png", Caption: fill(worstParagraph, 1024), Status: "sent", Size: 9_876_543, At: mediaAt},
		{Kind: "voice", MimeType: "audio/ogg", Filename: "file.ogg", Status: "sent", Size: 48_213, At: mediaAt + 1},
		{Kind: "document", MimeType: "application/pdf", Filename: worstDeck, Caption: "Jadwal imunisasi", Status: "failed", Size: 16_777_000, Error: ptr("Call to 'sendDocument' failed! (413: Request Entity Too Large) " + worstLongURL), At: mediaAt + 2},
	})
	k.Message(web, "assistant", "Udah aku kirim gambarnya ya.", next(), MsgExtra{RunID: &mediaRun})
	k.Message(web, "user", `{"event":"deployment.succeeded","repository":"northwind-industries-holdings/platform-infrastructure","sha":"9f8e7d6c5b4a4c3d8e2f1a0b9c8d7e6f9f8e7d6c","url":"`+worstLongURL+`","actor":"`+worstEmail+`"}`, next(), MsgExtra{SenderID: ptr("hook:github-actions-deploy")})
	foxAt := next()
	k.Message(web, "user", "🦊", foxAt)
	var groceries []string
	for i := 0; i < 40; i++ {
		groceries = append(groceries, fmt.Sprintf("%d. beli %s", i+1, []string{"beras", "gula", "minyak goreng", "telur", "kopi"}[i%5]))
	}
	k.Message(web, "user", strings.Join(groceries, "\n"), next())
	k.Message(web, "assistant", "Đặng Thị Ngọc Hân nhắn: ก็ที่นี่ผู้ใหญ่ชี้ กตัญญูรู้คุณ. Ừ, được rồi.", next())
	heldAt := next()
	k.Message(web, "user", "ini belum dibalas", heldAt, MsgExtra{Status: "pending"})
	k.Message(web, "user", "ini diabaikan", next(), MsgExtra{Status: "ignored", IgnoreReason: ptr("not on the allowlist")})

	// Three approvals waiting at once, one of them already past its deadline.
	k.Approval(Approval{RunID: bigRun, ChatID: web.ID, Tool: within(worstToolLong, L.toolName), ToolClass: "destructive",
		ArgsPreview: ptr(within(fill(`{"ids":["`+worstPastedBlob[:120]+`"],"confirm":true,"url":"`+worstLongURL+`"}`, L.approvalArgs), L.approvalArgs)), ExpiresAt: now + 10*MIN, CreatedAt: now - 2*MIN,
		// The longest reason the card explains.
		Reason: ptr("sends-file")})
	k.Approval(Approval{RunID: bigRun, ChatID: web.ID, Tool: "mcp-linear__delete_issue", ToolClass: "write", ArgsPreview: ptr(`{"id":"PAL-123"}`), ExpiresAt: now - 12*D, CreatedAt: now - 12*D - 10*MIN})
	k.Approval(Approval{RunID: bigRun, ChatID: web.ID, Tool: "x__y", ToolClass: "read", ExpiresAt: now + 45_000, CreatedAt: now - MIN, Reason: ptr("set-to-ask")})

	// --- jobs: listed oldest first, so the order here is the order on screen -----
	var jobOrder int64
	job := func(v Job) string {
		v.CreatedAt = ptr(now - D + jobOrder)
		jobOrder++
		return k.Job(v)
	}

	cappedJob := job(Job{
		Name:          within("daily_sales_recap_northwind_malang_sidoarjo_batu_pasuruan_q4_2026_final", L.jobName),
		Kind:          "job",
		RRule:         within(worstRRuleLong, L.rrule),
		TZ:            worstTZLong,
		Prompt:        "Recap.",
		ChatID:        family.ID,
		Status:        "running",
		NextRunAt:     ptr(now + 45_000),
		LastRunAt:     ptr(now - 5*MIN),
		LastStatus:    ptr("error"),
		LastResult:    ptr(within(fill(worstStackFirst+" while fetching "+worstLongURL+" ", L.jobResult-1)+"…", L.jobResult)),
		DailyTokenCap: ptr[int64](1000),
	})
	job(Job{Name: "J", Kind: "heartbeat", RRule: "FREQ=DAILY", TZ: "UTC", Prompt: "x", ChatID: jo.ID, Enabled: ptr(false), DailyTokenCap: ptr[int64](5_000_000)})
	briefing := job(Job{Name: within("Rekap penjualan harian Northwind untuk Malang, Sidoarjo, Batu dan sekitar", L.jobName), Kind: "briefing", RRule: "FREQ=DAILY;BYHOUR=7;BYMINUTE=0", TZ: "Asia/Makassar", Prompt: "Brief me.", ChatID: aleksandra.ID, NextRunAt: ptr(now + 10*H), LastRunAt: ptr(now - 14*H), LastStatus: ptr("ok"), LastResult: ptr("ok"), DailyTokenCap: ptr[int64](5_000_000)})
	// Ran, but the runtime never wrote a status.
	job(Job{Name: "تذكير يومي بتقرير المبيعات", RRule: "FREQ=WEEKLY;BYDAY=MO", TZ: "Asia/Riyadh", Prompt: "x", ChatID: arabic.ID, NextRunAt: ptr(now + 3*D), LastRunAt: ptr(now - 4*D)})
	// A status the dashboard has no tone for.
	job(Job{Name: "Budget watcher", RRule: "FREQ=HOURLY", TZ: "Asia/Makassar", Prompt: "x", ChatID: web.ID, NextRunAt: ptr(now + 20*MIN), LastRunAt: ptr(now - 40*MIN), LastStatus: ptr("budget_exceeded_daily_token_cap_reached"), LastResult: ptr("Stopped: the daily cap of 100,000,000 tokens was reached at 23:59.")})
	// Its chat was removed after the job was made.
	job(Job{Name: "Orphaned job", RRule: "FREQ=DAILY", TZ: "Asia/Makassar", Prompt: "x", ChatID: worstRemoved, NextRunAt: ptr(now + 2*H), LastRunAt: ptr(now - 22*H), LastStatus: ptr("ok"), LastResult: ptr("**Markdown** in a result\nwith a second line and a `code` span.")})
	// The runtime was down for 12 days: enabled, and long overdue.
	job(Job{Name: "Overdue", RRule: "FREQ=DAILY", TZ: "Asia/Makassar", Prompt: "x", ChatID: web.ID, NextRunAt: ptr(now - 12*D), LastRunAt: ptr(now - 13*D), LastStatus: ptr("aborted"), LastResult: ptr("")})
	job(Job{Name: "Tax filing reminder", RRule: "FREQ=YEARLY;BYMONTH=12;BYMONTHDAY=31;BYHOUR=23;BYMINUTE=30", TZ: "America/Los_Angeles", Prompt: "x", ChatID: web.ID, NextRunAt: ptr(utcMs(2030, 1, 1, 7, 30)), LastRunAt: ptr(utcMs(2023, 1, 1, 7, 30)), LastStatus: ptr("ok"), LastResult: ptr("Done.")})
	job(Job{Name: "🔥🔥🔥", RRule: "FREQ=DAILY", TZ: "Asia/Makassar", Prompt: "x", ChatID: fox.ID, NextRunAt: ptr(now + H)})
	job(Job{Name: "Daily briefing", Kind: "briefing", RRule: "FREQ=DAILY;BYHOUR=7", TZ: "Asia/Makassar", Prompt: "x", ChatID: web.ID, NextRunAt: ptr(now + 10*H)})
	job(Job{Name: "Daily briefing", Kind: "briefing", RRule: "FREQ=DAILY;BYHOUR=7", TZ: "Asia/Makassar", Prompt: "x", ChatID: web.ID, NextRunAt: ptr(now + 10*H)})
	job(Job{Name: "<script>alert(1)</script>", RRule: "FREQ=DAILY", TZ: "Asia/Makassar", Prompt: "x", ChatID: script.ID, NextRunAt: ptr(now + H)})
	job(Job{Name: "Đặng Thị Ngọc Hân nhắc việc", RRule: "FREQ=DAILY", TZ: "Asia/Ho_Chi_Minh", Prompt: "x", ChatID: vietnamese.ID, NextRunAt: ptr(now + H), LastRunAt: ptr[int64](0), LastStatus: ptr("ok"), LastResult: ptr("ok")})
	job(Job{Name: "Benachrichtigungseinstellungen-Synchronisierung", Kind: "heartbeat", RRule: "FREQ=MINUTELY;INTERVAL=30", TZ: "Europe/Berlin", Prompt: "x", ChatID: web.ID, NextRunAt: ptr(now + 30*MIN), LastRunAt: ptr(now - 30*MIN), LastStatus: ptr("running")})

	// --- flows (RFC flows): the step and trigger caps, every run status, RTL ---
	worstFlows(k, family)

	// --- runs: every status and trigger, the extremes of every number ------------
	// 142% of a 1,000 token cap, today.
	k.Run(Run{ChatID: &family.ID, JobID: &cappedJob, Trigger: "schedule", Model: ptr("claude-sonnet-4-6"), TokensIn: ptr[int64](1300), TokensOut: ptr[int64](120), Status: "budget", Error: ptr("Daily token cap reached for this job (1,420 of 1,000)."), StartedAt: now - 4*MIN, Ms: ptr[int64](59_999)})
	k.Run(Run{ChatID: &aleksandra.ID, Trigger: "message", Status: "running", StartedAt: now - 5000})
	k.Run(Run{ChatID: &web.ID, Trigger: "approval", Model: ptr("claude-sonnet-4-6"), TokensIn: ptr[int64](12), TokensOut: ptr[int64](1), Tainted: ptr(true), Status: "awaiting_approval", StartedAt: now - 2*MIN, Ms: ptr[int64](0)})
	k.Run(Run{ChatID: &noTitleGroup.ID, Trigger: "message", Model: ptr(within(worstModelLong, L.model)), TokensIn: ptr[int64](1_284_000), TokensOut: ptr[int64](99_999), Tainted: ptr(true), Status: "error", Error: ptr(worstStack + "\n    caused by: 502 Bad Gateway from " + worstLongURL), StartedAt: now - 6*MIN, Ms: ptr[int64](999)})
	// No chat and no job: a webhook that never matched one.
	k.Run(Run{Trigger: "hook", Model: ptr("o"), TokensIn: ptr[int64](0), TokensOut: ptr[int64](0), Status: "aborted", Error: ptr(""), StartedAt: now - 7*MIN, Ms: ptr[int64](1000)})
	k.Run(Run{ChatID: &arabic.ID, Trigger: "reminder", Model: ptr("claude-haiku-4-5-20251001"), TokensIn: ptr[int64](999), TokensOut: ptr[int64](1), Status: "ok", StartedAt: now - 8*MIN, Ms: ptr[int64](9_999)})
	// The job and the chat were deleted later: only their ids are left.
	k.Run(Run{JobID: ptr("job_0mhremoved0000000000"), Trigger: "schedule", Model: ptr("claude-sonnet-4-6"), TokensIn: ptr[int64](21_000), TokensOut: ptr[int64](1400), Status: "ok", ResultPreview: ptr(within(fill(worstParagraph, L.jobResult), L.jobResult)), StartedAt: now - 9*MIN, Ms: ptr[int64](15_000)})
	k.Run(Run{ChatID: ptr(worstRemoved), Trigger: "message", Model: ptr("claude-sonnet-4-6"), TokensIn: ptr[int64](4000), TokensOut: ptr[int64](300), Status: "ok", StartedAt: now - 10*MIN, Ms: ptr[int64](60_000)})
	k.Run(Run{ChatID: &jo.ID, JobID: &briefing, Trigger: "schedule", Model: ptr("claude-sonnet-4-6"), TokensIn: ptr[int64](1), TokensOut: ptr[int64](0), Status: "ok", StartedAt: now + 2*H, Ms: ptr[int64](86_400_000)})
	k.Run(Run{ChatID: &priya.ID, Trigger: "message", Model: ptr("gpt-4-0613"), TokensIn: ptr[int64](8000), TokensOut: ptr[int64](2000), Status: "ok", StartedAt: now - 3*365*D, Ms: ptr[int64](4200)})
	// The last two weeks for the usage chart: one day a hundred times the others,
	// a few days with nothing, and more models than the breakdown shows.
	usageChats := []string{aleksandra.ID, family.ID, cjk.ID, christopher.ID}
	// Every agent kind for the per-agent breakdown: the longest name, a short one, a deleted one, and none (runs from before agents).
	usageAgents := []*string{&arisan, &cs, ptr("agt_deleted"), nil}
	for day := int64(1); day < 14; day++ {
		if day == 4 || day == 5 || day == 11 {
			continue
		}
		for i := int64(0); i < 3; i++ {
			in, out := 3000+day*700+i*200, 200+i*40
			if day == 2 {
				in, out = 40_000_000, 400_000
			}
			chat := at(usageChats, day+i)
			k.Run(Run{ChatID: &chat, AgentID: at(usageAgents, day+i), Trigger: "message", Model: ptr(fmt.Sprintf("model-%02d-preview", (day*3+i)%26)),
				TokensIn: &in, TokensOut: &out, Status: "ok", StartedAt: now - day*D - i*H, Ms: ptr(2000 + i*300)})
		}
	}

	// --- reminders ----------------------------------------------------------------
	remind := k.Reminder
	// Upcoming, soonest first. The first ones are already overdue.
	remind(Reminder{ChatID: family.ID, Text: within(fill("Kirim laporan mingguan ke "+worstEmail+" lewat "+worstLongURL+" lalu konfirmasi ke grup. ", L.reminderText), L.reminderText), TZ: worstTZLong, FireAt: now - 12*D, Status: "pending", SmartPrompt: ptr("Summarize the week first.")})
	remind(Reminder{ChatID: jo.ID, Text: "x", TZ: "UTC", FireAt: now - 30_000, Status: "firing"})
	remind(Reminder{ChatID: worstRemoved, Text: "Bayar listrik\nBayar air\nBayar internet", TZ: "Asia/Makassar", FireAt: now + 40_000, Status: "pending"})
	remind(Reminder{ChatID: arabic.ID, Text: "تذكير: اجتماع الغد الساعة 9 (Q3 report)", TZ: "Asia/Riyadh", FireAt: now + 59*MIN, Status: "pending"})
	remind(Reminder{ChatID: noTitleGroup.ID, Text: worstLongURL, TZ: "Asia/Makassar", FireAt: now + 5*H, Status: "pending"})
	for _, c := range []string{aleksandra.ID, cjk.ID, link.ID} {
		remind(Reminder{ChatID: c, Text: "Standup", TZ: "Asia/Makassar", FireAt: now + 20*H, Status: "pending"})
	}
	remind(Reminder{ChatID: script.ID, Text: "<script>alert(1)</script> &amp; **bold**", TZ: "Asia/Makassar", FireAt: now + 2*D, Status: "pending"})
	remind(Reminder{ChatID: fox.ID, Text: "🦊", TZ: "Asia/Makassar", FireAt: now + 3*D, Status: "pending", SmartPrompt: ptr("x")})
	remind(Reminder{ChatID: vietnamese.ID, Text: "Đặng Thị Ngọc Hân: gọi lại cho khách", TZ: "Asia/Ho_Chi_Minh", FireAt: now + 11*30*D, Status: "pending"})
	// New Year's Eve in Los Angeles is already January 1 in the owner's zone.
	remind(Reminder{ChatID: christopher.ID, Text: "File taxes", TZ: "America/Los_Angeles", FireAt: utcMs(2030, 1, 1, 7, 30), Status: "pending"})
	// Recurring.
	remind(Reminder{ChatID: family.ID, Text: within(fill(worstParagraph, L.reminderText), L.reminderText), RRule: ptr(within(worstRRuleLong, L.rrule)), TZ: worstTZLong, FireAt: now + 4*MIN, Status: "pending", SmartPrompt: ptr("x")})
	remind(Reminder{ChatID: jo.ID, Text: "y", RRule: ptr("FREQ=DAILY"), TZ: "UTC", FireAt: now + 6*H, Status: "pending"})
	remind(Reminder{ChatID: worstRemoved, Text: "Standup", RRule: ptr("FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"), TZ: "Asia/Makassar", FireAt: now + 20*H, Status: "pending", LastFiredAt: ptr(now - 4*H)})
	remind(Reminder{ChatID: arabic.ID, Text: "صلاة الجمعة", RRule: ptr("FREQ=WEEKLY;BYDAY=FR;BYHOUR=11;BYMINUTE=45"), TZ: "Asia/Riyadh", FireAt: now + 2*D, Status: "firing"})
	remind(Reminder{ChatID: christopher.ID, Text: "Renew the domain", RRule: ptr("FREQ=YEARLY;BYMONTH=12;BYMONTHDAY=31"), TZ: "America/Los_Angeles", FireAt: utcMs(2030, 1, 1, 7, 30), Status: "pending"})
	// Done and cancelled, newest first.
	remind(Reminder{ChatID: family.ID, Text: within(fill(worstParagraph, L.reminderText), L.reminderText), TZ: worstTZLong, FireAt: now - H, Status: "done", LastFiredAt: ptr(now - H), UpdatedAt: ptr(now - 1000)})
	remind(Reminder{ChatID: jo.ID, Text: "z", TZ: "UTC", FireAt: now - 2*H, Status: "cancelled", UpdatedAt: ptr(now - 2000)})
	remind(Reminder{ChatID: worstRemoved, Text: "Standup", RRule: ptr(within(worstRRuleLong, L.rrule)), TZ: "Asia/Makassar", FireAt: now - 3*D, Status: "cancelled", UpdatedAt: ptr(now - 3000)})
	remind(Reminder{ChatID: priya.ID, Text: "Old one", TZ: "Asia/Makassar", FireAt: now - 3*365*D, Status: "done", LastFiredAt: ptr(now - 3*365*D), UpdatedAt: ptr(now - 4000)})
	remind(Reminder{ChatID: sam.ID, Text: "No timestamp", TZ: "UTC", FireAt: 0, Status: "done", UpdatedAt: ptr(now - 5000)})

	// --- watches (PLAN 6e): topic at most 80 units, summary 300, message 3000.
	// The CJK one hasn't started yet (starts_at) ---
	watch := k.Watch
	// Running, by next check. The first is overdue (Palui was down), one failure
	// from stopping and one token from its cap.
	watch(Watch{ChatID: family.ID, Topic: within(fill("Laba bersih resmi Danantara 2026 dari laporan keuangan teraudit ", 80), 80), Question: within(fill(worstParagraph, 1000), 1000),
		NextCheckAt: ptr(now - 2*H), ExpiresAt: now + 13*D, EveryMin: 15, Checks: 1_284, Fails: 4, LastCheckAt: ptr(now - 2*H - 15*MIN), LastRunID: &bigRun, LastError: ptr(worstStackFirst),
		LastSummary: within(fill("Belum ada rilis resmi; "+worstLongURL+" masih memuat laporan kuartal lalu. ", 300), 300), TokensUsed: 999_999, CreatedBy: "Keluarga Besar Bani H. Abdul Karim Hasan"})
	watch(Watch{ChatID: worstRemoved, Topic: "x", Status: "checking", NextCheckAt: ptr(now - 30_000), ExpiresAt: now + H})
	watch(Watch{ChatID: arabic.ID, Topic: "إعلان نتائج القبول الجامعي", NextCheckAt: ptr(now + 4*MIN), ExpiresAt: now + 2*D, Checks: 3, LastCheckAt: ptr(now - 26*MIN), LastSummary: "لم يتم نشر النتائج بعد على الموقع الرسمي", TokensUsed: 12_480})
	watch(Watch{ChatID: script.ID, Topic: "<script>alert(1)</script> &amp; **bold**", NextCheckAt: ptr(now + 20*MIN), ExpiresAt: now + 3*D, Checks: 1, LastCheckAt: ptr(now - 10*MIN), LastSummary: "<img src=x onerror=alert(1)>", TokensUsed: 2_100})
	watch(Watch{ChatID: fox.ID, Topic: "🦊", NextCheckAt: ptr(now + 23*H), ExpiresAt: now + 23*H, EveryMin: 1440, Checks: 6, LastCheckAt: ptr(now - H), LastSummary: worstLongURL, TokensUsed: 48_000})
	watch(Watch{ChatID: cjk.ID, Topic: "苹果新品发布会日期", NextCheckAt: ptr(now + 5*H), ExpiresAt: now + 14*D, EveryMin: 360, LastSummary: "", StartsAt: ptr(now + 5*H)})
	// Ended, newest first.
	watch(Watch{ChatID: family.ID, Topic: within(fill("Pengumuman hasil seleksi CPNS Kemenkeu formasi 2026 ", 80), 80), Status: "done", ExpiresAt: now + 5*D, Checks: 212, LastCheckAt: ptr(now - MIN), LastRunID: &bigRun,
		LastSummary: "Sudah keluar.", Result: ptr(within(fill("Pengumuman resmi sudah terbit di "+worstLongURL+" , daftar nama ada di lampiran PDF halaman 4 sampai 37. ", 3000), 3000)),
		TokensUsed: 640_212, EndedAt: ptr(now - MIN)})
	watch(Watch{ChatID: jo.ID, Topic: "Tiket konser", Status: "failed", ExpiresAt: now + D, Checks: 9, Fails: 5, LastCheckAt: ptr(now - 2*H), LastError: ptr(worstStack), TokensUsed: 31_000, EndedAt: ptr(now - 2*H)})
	watch(Watch{ChatID: worstRemoved, Topic: "Harga emas Antam turun di bawah 1,5 juta", Status: "expired", ExpiresAt: now - 3*D, Checks: 672, LastCheckAt: ptr(now - 3*D), LastRunID: ptr("run_0mhremoved0000000000"), LastSummary: "Masih 1.612.000 per gram.", TokensUsed: 1_000_000, EndedAt: ptr(now - 3*D)})
	watch(Watch{ChatID: vietnamese.ID, Topic: "Đặng Thị Ngọc Hân: kết quả thi", Status: "cancelled", ExpiresAt: now + 7*D, EndedAt: ptr(now - 4*D)})
	// An old row without ended_at sorts by updated_at.
	watch(Watch{ChatID: sam.ID, Topic: "No end time", Status: "expired", ExpiresAt: now - 20*D, Checks: 1})

	// --- events: written last, so these are the first rows of the Activity list ---
	for _, e := range []Event{
		{At: now - 3*365*D, Level: "info", ConnectorID: ptr("telegram"), Message: "on"},
		{At: 0, Level: "warn", ConnectorID: ptr("whatsapp"), Message: "Clock was reset: this event has no timestamp"},
		{At: now - 20*MIN, Level: "info", ConnectorID: ptr("mcp-files"), Message: "مرحبا: تم الاتصال بالخادم (connected in 85 ms)"},
		{At: now - 19*MIN, Level: "debug", ConnectorID: ptr("cliproxy"), Message: "🦊"},
		{At: now - 18*MIN, Level: "info", ConnectorID: ptr("mcp-rnd"), Message: "<script>alert(1)</script> &amp; **bold**"},
		// A connector that was removed last week still has rows here.
		{At: now - 17*MIN, Level: "warn", ConnectorID: ptr("mcp-removed-last-week"), Kind: "remove", Message: "Removed, credentials deleted"},
		{At: now - 16*MIN, Level: "info", Message: ""},
		{At: now - 15*MIN, Level: "error", Kind: "system", Message: "Backup failed: ENOSPC: no space left on device, write '/data/backups/palui-predeploy-2026-11-11T04-05-13-123Z-9f8e7d6c5b4a4c3d8e2f1a0b9c8d7e6f.db.gz'"},
		{At: now - 14*MIN, Level: "info", ConnectorID: ptr("hooks"), Kind: "hook", Message: `{"event":"deployment.succeeded","repository":"northwind-industries-holdings/platform-infrastructure","sha":"9f8e7d6c5b4a4c3d8e2f1a0b9c8d7e6f9f8e7d6c","screenshot":"` + worstPastedBlob + `"}`},
		{At: now + D, Level: "info", ConnectorID: ptr("jobs"), Kind: "job", Message: "Scheduled ahead of time by a host with the wrong clock"},
		{At: now - 13*MIN, Level: "debug", ConnectorID: ptr("x"), Message: "y"},
		{At: now - 12*MIN, Level: "warn", ConnectorID: ptr("gateway-litellm"), Kind: "status", Message: "paused: Paused by the daily token cap (100,000,000 of 100,000,000 used)"},
		{At: now - 11*MIN, Level: "error", ConnectorID: ptr("mcp-northwind-industries-holdings-internal-knowledge-base-prod"), Kind: "status", Message: "error: " + fill(worstStack+"\n", 2000)},
	} {
		k.Event(e)
	}

	// --- outbound: the longest name, note and text, every send status, a removed contact ---
	k.Setting("outbound", obj("enabled", true, "perContactPerDay", 50, "perDay", 200, "holdSeconds", 120, "signatureOn", true,
		"signature", within("—\n_Dikirim otomatis oleh asisten AI Muhammad Rizky Pratama. Balasan ke nomor ini tidak dibaca, silakan hubungi beliau langsung di nomornya ya_", 150),
		"pastSignatures", []any{}))
	longName := within("Muhammad Fadhlurrahman Al-Farisi bin H. Abdul Karim Hasan", L.contactName)
	longContact := k.Chat("whatsapp", "6282200001001@s.whatsapp.net", longName, ChatOpts{Allowed: ptr(false)})
	k.Contact(longContact,
		Contact{Name: longName, Address: "6282200001001", Policy: "allow", Note: ptr(within(fill("Adik ipar, kerja di Malang, jangan chat sebelum jam 7 pagi. ", L.contactNote), L.contactNote))},
		[]Send{
			{Text: within(fill("Halo, ini asisten Rizky. "+worstParagraph+" ", L.outboundText), L.outboundText), Status: "pending", At: now - 5_000, Held: true, ApprovedBy: "policy"},
			{Text: "Rizky otw ya", Status: "sent", At: now - 20_000, ApprovedBy: "policy"},
			{Text: "Pengingat arisan besok jam 10", Status: "failed", At: now - 2*H, Error: ptr(within(fill(worstStackFirst+" ", 300), 300))},
			{Text: "Dibatalin", Status: "cancelled", At: now - 3*D, Error: ptr("cancelled by the owner")},
			{Text: "Rizky belum jawab check-in sholat Maghrib.", Status: "sending", At: now - 1000, ApprovedBy: "flow_version"},
		},
		[]Scheduled{
			{Text: within(fill("Kabar mingguan: ", L.outboundText), L.outboundText), FireAt: now + 3*D, RRule: ptr(within(worstRRuleLong, L.rrule))},
			{Text: "Jangan lupa jemput jam 8 ya", FireAt: now + 10*H},
		})
	k.Contact(arabic, Contact{Name: "نور الهدى عبد الرحمن", Address: "966500000000"}, []Send{{Text: "مرحبا، زكي في الطريق", Status: "sent", At: now - 31*D}}, nil)
	k.Contact(christopher, Contact{Name: "Christopher Alexander Montgomery III", Address: "1000000004", AgentID: arisan}, nil, []Scheduled{{Text: "Meeting moved to 3pm", FireAt: now + 2*365*D}})
	k.Contact(single, Contact{Name: "J", Address: "6281200000001"}, nil, nil)
	gone := k.Chat("whatsapp", "6281299999999@s.whatsapp.net", "Removed", ChatOpts{Allowed: ptr(false)})
	k.Contact(gone, Contact{Name: "Mantan kontak", Address: "6281299999999", Removed: true}, []Send{{Text: "Pesan lama ke kontak yang udah dihapus", Status: "sent", At: now - 12*D}}, nil)

	// --- settings lists -----------------------------------------------------------
	k.Passkey(Passkey{CreatedAtNull: true})
	k.Passkey(Passkey{Name: ptr("J"), DeviceType: "singleDevice", BackedUp: ptr(false), CreatedAt: ptr(now - 3*365*D)})
	k.Passkey(Passkey{Name: ptr("Aleksandra Wiśniewska-Kowalczyk's MacBook Pro 16-inch (Touch ID), synced through iCloud Keychain"), CreatedAt: ptr(now - 20_000)})
	k.Passkey(Passkey{Name: ptr("هاتف نور الهدى"), CreatedAt: ptr(now - 12*D)})
	k.Passkey(Passkey{Name: ptr("YubiKey-5C-NFC-FIPS-serial-0123456789-office-backup-key-do-not-lose"), DeviceType: "singleDevice", BackedUp: ptr(false), CreatedAt: ptr(now + 2*H)})
	k.Passkey(Passkey{Name: ptr("   "), CreatedAt: ptr[int64](0)})
	// MCP access: the 60-character name cap, a 100-character client name with a
	// long client URI, RTL, one letter, never used and used a second ago.
	k.MCPGrant(MCPGrant{Name: "Claude Code on the office build server in rack B, slot 12 v2", Hint: ptr("Zq9_"), CreatedAt: now - 400*D})
	k.MCPGrant(MCPGrant{Name: "J", Hint: ptr("-_-_"), CreatedAt: now - 20_000, LastUsedAt: ptr(now - 1_000)})
	k.MCPGrant(MCPGrant{Name: "وكيل الذكاء الاصطناعي في المكتب", Hint: ptr("a1B2"), CreatedAt: now - 3*D, LastUsedAt: ptr(now - 2*H)})
	k.MCPGrant(MCPGrant{Name: "Claude", Client: ptr("Claude"), ClientURI: ptr("https://claude.ai"), CreatedAt: now - 10*D, LastUsedAt: ptr(now - 5*MIN)})
	k.MCPGrant(MCPGrant{Name: "Workspace Automation Assistant for the Finance and Operations Team (staging environment, do not use)", Client: ptr("Workspace Automation Assistant for the Finance and Operations Team (staging environment, do not use)"),
		ClientURI: ptr("https://very-long-subdomain-for-an-internal-tool.automation.example.com/integrations/model-context-protocol/callback"), CreatedAt: now - 2*365*D})

	// New version notice on in two chats, plus one that was removed since.
	k.Setting("deployNoticeChats", []string{family.ID, arabic.ID, worstRemoved})

	k.Hook(Hook{Name: within("github-actions-deploy-notifications-northwind-industries-pro", L.hookName), ChatID: family.ID, Mode: "summarize", LastAt: ptr(now - 20_000), Slug: "9f8e7d6c5b4a4c3d"})
	k.Hook(Hook{Name: "J", ChatID: jo.ID})
	k.Hook(Hook{Name: "تنبيهات النشر", ChatID: arabic.ID, LastAt: ptr(now - 3*365*D)})
	// Its chat is gone, and it has been switched off.
	k.Hook(Hook{Name: "Sentry alerts for the Northwind production project (payments)", ChatID: worstRemoved, Mode: "summarize", Enabled: ptr(false), LastAt: ptr[int64](0)})
	k.Hook(Hook{Name: "<b>Stripe</b> &amp; friends", ChatID: noTitleGroup.ID, LastAt: ptr(now + 2*H)})
	k.Hook(Hook{Name: "Uptime", ChatID: aleksandra.ID, LastAt: ptr(now - 12*D)})

	// --- saved attachments: the longest title, description and file name the tools allow ---
	filename := strx.Slice16(strings.Repeat("umowa_najmu_aneks_nr_3_podpisana_0123456789abcdefghijklmnopqrstuvwxyz_", 3), L.attachmentFilename-4) + ".pdf"
	longest := k.Attachment(Attachment{
		ChatID:      aleksandra.ID,
		Title:       within(fill("Umowa najmu mieszkania Wiśniewska-Kowalczyk, aneks nr 3 z podpisami obu stron i pieczęcią notariusza ", L.attachmentTitle), L.attachmentTitle),
		Description: within(fill(worstParagraph, L.attachmentDescription), L.attachmentDescription),
		Kind:        "pdf",
		Filename:    within(filename, L.attachmentFilename),
		Size:        ptr[int64](10 * 1024 * 1024),
		CreatedAt:   ptr(now - 20_000),
	})
	// Many live links: one about to expire, one opened a huge number of times, some made by the agent.
	k.Share(longest, Share{Visibility: "public", Duration: "1h", CreatedAt: ptr(now - 59*60_000)})
	k.Share(longest, Share{Visibility: "public", Duration: "7d", OpenCount: 1_234_567, CreatedBy: aleksandra.ID})
	for i := int64(0); i < 38; i++ {
		visibility := "public"
		if i%2 != 0 {
			visibility = "private"
		}
		k.Share(longest, Share{Visibility: visibility, Duration: "24h", OpenCount: i, CreatedAt: ptr(now - i*60_000)})
	}
	k.Attachment(Attachment{ChatID: arabic.ID, Title: "بطاقة الهوية", Description: "", Kind: "jpeg", Size: ptr[int64](1), CreatedAt: ptr(now - 3*365*D)})
	k.Attachment(Attachment{ChatID: worstRemoved, Title: "J", Kind: "jpeg", Size: ptr[int64](999_999), CreatedAt: ptr(now + 2*H)})
	// Auto-saved from a group: the longest sender name WhatsApp shows, a caption
	// at the description limit, a sender with no name, and one sent long before it was saved.
	k.Attachment(Attachment{
		ChatID:      noTitleGroup.ID,
		Title:       within(fill("Notulen rapat pengurus RT 07 Kelurahan Guntung Manggis tentang iuran keamanan ", 80), 80),
		Description: within(fill(worstParagraph, L.attachmentDescription), L.attachmentDescription),
		Kind:        "jpeg",
		Size:        ptr[int64](10 * 1024 * 1024),
		SenderID:    "628115550199@s.whatsapp.net",
		SenderName:  within("Sekretaris RT 07 Guntung Manggis 🏘️ (semua catatan rapat dikumpulkan di sini)", 80),
		SentAt:      ptr(now - 50_000),
		CreatedAt:   ptr(now - 40_000),
	})
	k.Attachment(Attachment{ChatID: noTitleGroup.ID, Title: "Dokumen", Kind: "pdf", Filename: worstDeck, Size: ptr[int64](2048), SenderID: "98765432101234@lid", SentAt: ptr(now - 400*D), CreatedAt: ptr(now - 2*D)})
	k.Attachment(Attachment{ChatID: cjk.ID, Title: "身份证 王秀英 正反面", Description: "身份证正反面照片，有效期至2036年。", Kind: "png", Filename: "身份证_王秀英.png", Size: ptr[int64](1536), CreatedAt: ptr(now - 12*D)})

	// An HTTP API credential at every limit: the longest label, 20 domains, a
	// long query parameter and a status detail at its limit. Last, so its rows
	// don't shift any earlier event id.
	httpDomains := []string{"api.northwind.example.com"}
	for i := 1; i <= 19; i++ {
		httpDomains = append(httpDomains, fmt.Sprintf("*.region-%02d.northwind-holdings.example.com", i))
	}
	k.Connector("http-northwind-industries-reporting", "http", ConnectorOpts{
		Label:   ptr(within("Northwind Industries Holdings reporting API (every region, read and write)", L.connectorLabel)),
		Status:  "error",
		Trust:   ptr("external"),
		Detail:  ptr(within(fill("A key needs named domains. * only works with auth none. ", L.statusDetail), L.statusDetail)),
		Config:  obj("domains", strings.Join(httpDomains, ", "), "auth", "query", "queryParam", "northwind_holdings_reporting_service_access_token_for_every_region", "policy", "ask"),
		Secrets: sec("value", "nw_0123456789abcdef0123456789abcdef"),
	})
	worstProactive(k, web)
	worstNotices(k, web, foxAt, heldAt)
}

// worstNotices is what Palui sends to the web chat outside a reply: fixed
// texts (outbox source "system"), the model-off notice after the emoji and a
// retry hold with the longest error under the pending message, then a late
// reminder. One more that never went out stays hidden. Last, so no earlier id
// shifts.
func worstNotices(k *Kit, web db.Chat, foxAt, heldAt int64) {
	notice := func(id, text, status string, at int64) {
		var sentAt any
		if status == "sent" {
			sentAt = at
		}
		k.insert("outbox", col{"id", id}, col{"chat_id", web.ID}, col{"channel", web.Channel}, col{"payload", str(obj("text", text))}, col{"status", status}, col{"attempts", 1}, col{"next_attempt_at", at},
			col{"source", "system"}, col{"created_at", at}, col{"sent_at", sentAt})
	}
	notice("out_fx_off", "Model lagi off. Nyalakan: `/connectors on mcp-northwind-industries-holdings-internal-knowledge-base-prod`", "sent", foxAt+2_000)
	// shortError keeps 160 UTF-16 units of the cause.
	cause := strx.Slice16("Failed after 2 attempts. Last error: 503 Service Unavailable from "+worstLongURL, 160)
	notice("out_fx_hold", "Model lagi gak bisa dihubungi ("+cause+"). Pesannya aku simpan, nanti aku coba lagi otomatis.", "sent", heldAt+2_000)
	notice("out_fx_failed", "Waduh, gagal jawab: timeout. Coba lagi bentar ya.", "failed", heldAt+3_000)
	// A plain reminder firing late, with its buttons (the web chat shows only the text).
	payload := obj("text", "⏰ "+within(worstParagraph, 400)+" (telat, harusnya Sen 9 Nov 09.00)", "actions", []any{obj("id", "rem:done:rem_fx_web", "label", "Selesai"), obj("id", "rem:snooze:rem_fx_web:10m", "label", "Tunda 10m")})
	k.insert("outbox", col{"id", "out_fx_rem"}, col{"chat_id", web.ID}, col{"channel", web.Channel}, col{"payload", str(payload)}, col{"status", "sent"}, col{"attempts", 1}, col{"next_attempt_at", foxAt + 30_000},
		col{"source", "reminder:rem_fx_web"}, col{"created_at", foxAt + 30_000}, col{"sent_at", foxAt + 30_000})
}

// worstFlows is worst.ts's flows block: the step and trigger caps, every run
// status, RTL.
func worstFlows(k *Kit, flowChat db.Chat) {
	now := k.Now
	L := limits
	longName := within("Rekap-penjualan-harian-Northwind-untuk-Malang-Sidoarjo-dan-Probolinggo", L.flowName)
	bigWhen := `len(steps.deals.data.items) > 3 and not empty(steps.deals.data.items) and steps.deals.data.items.0.stage == "masuk" or daysUntil(steps.deals.data.items.0.due) <= 3`
	steps := func(lastText string) []any {
		var out []any
		for i := 0; i < L.flowSteps; i++ {
			switch i {
			case 0:
				out = append(out, obj("id", "deals", "kind", "tool", "tool", worstToolLong, "args", obj("department", "penjualan-dan-pemasaran-wilayah-jawa-timur", "week", "{{now.date}}", "url", worstLongURL)))
			case 1:
				out = append(out, obj("id", "big_enough", "kind", "if", "when", bigWhen, "then", "s2", "else", nil))
			default:
				text := fill(fmt.Sprintf("Langkah %d: %s", i, worstParagraph), 400)
				if i == 39 && lastText != "" {
					text = lastText
				}
				st := obj("id", fmt.Sprintf("s%d", i), "kind", "message", "text", text)
				if i == 2 {
					st.Set("name", "Kirim ringkasan ke grup sebelum rapat Senin pagi, semua angka sudah dicek ulang")
				}
				out = append(out, st)
			}
		}
		return out
	}
	triggers := func() []any {
		var times []any
		for i := 0; i < 12; i++ {
			times = append(times, obj("time", fmt.Sprintf("%02d:15", 6+i), "label", fmt.Sprintf("Cek %d", i+1)))
		}
		out := []any{
			obj("id", "main", "kind", "schedule", "start", "deals", "source", obj("kind", "times", "times", times)),
			obj("id", "weekly", "kind", "schedule", "start", "deals", "source", obj("kind", "rrule", "rrule", "FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR;BYHOUR=7,12,17;BYMINUTE=0,30", "start", "2026-11-02T07:00")),
		}
		for i := 0; i < L.flowTriggers-2; i++ {
			out = append(out, obj("id", fmt.Sprintf("cmd%d", i), "kind", "chat", "command", fmt.Sprintf("/rekap_penjualan_%d_malang", i), "start", "deals"))
		}
		return out
	}
	var notified []any
	for i := 0; i < 40; i++ {
		notified = append(notified, fmt.Sprintf("pr-%d", 1000+i))
	}
	big := k.Flow(flowChat,
		obj("name", longName, "description", within(fill("Ambil deal Northwind, cek angka, kirim ringkasan ke grup keluarga dan tim. ", L.flowDescription), L.flowDescription), "triggers", triggers(), "steps", steps("")),
		FlowOpts{
			Enabled:   ptr(false),
			Failures:  5,
			LastError: ptr(within(fill("Step deals: "+worstStackFirst+" ", L.flowError), L.flowError)),
			Versions: []FlowVersion{
				{Definition: obj("name", longName, "triggers", triggers(), "steps", steps("Selesai.")), Note: ptr(within(fill("Ganti teks penutup biar lebih singkat. ", 200), 200))},
				{Definition: obj("name", longName, "triggers", triggers(), "steps", steps("")), CreatedBy: "owner:dashboard"},
			},
			State: obj("last_paid", "Listrik 2026-11-12", "streak", 12, "notified", notified),
		})
	var items []any
	for i := 0; i < 200; i++ {
		items = append(items, obj("id", fmt.Sprintf("deal_%d", i), "title", worstParagraph[:80], "stage", "masuk"))
	}
	bigIo := obj("ok", true, "data", obj("items", items))
	threeTexts := []FlowStep{}
	for i := 0; i < 3; i++ {
		threeTexts = append(threeTexts, FlowStep{StepID: fmt.Sprintf("s%d", i+2), Kind: "message", Status: "ok", Output: obj("text", fill(worstParagraph, 400))})
	}
	k.FlowRun(big, FlowRun{
		Status:      "failed",
		TriggerID:   ptr("main"),
		StartedAt:   now - 20*MIN,
		ScheduledAt: ptr(now - 20*MIN),
		Taint:       []string{"steps.deals", "trigger"},
		Trigger:     obj("kind", "schedule", "label", "Cek 1", "time", "06.15", "payload", worstPastedBlob),
		Error:       ptr(within(fill("Step s5: "+worstStack+" ", L.flowError), L.flowError)),
		Steps: append(append([]FlowStep{
			{StepID: "deals", Kind: "tool", Status: "error", Error: ptr("ECONNRESET"), Attempt: 1, Ms: ptr[int64](20_000)},
			{StepID: "deals", Kind: "tool", Status: "ok", Tainted: true, Attempt: 3, Input: obj("tool", worstToolLong, "args", obj("url", worstLongURL)), Output: obj("$truncated", true, "preview", strx.Slice16(str(bigIo), 4096)), Ms: ptr[int64](59_400)},
			{StepID: "big_enough", Kind: "if", Status: "ok", Branch: ptr("then"), Input: obj("when", bigWhen, "explain", `len(steps.deals.data.items) = 200, steps.deals.data.items.0.stage = "masuk"`), Output: obj("result", true)},
		}, threeTexts...), FlowStep{StepID: "s5", Kind: "message", Status: "error", Error: ptr("More than 5 messages in one run.")}),
	})
	k.FlowRun(big, FlowRun{Status: "skipped", SkipReason: ptr("late"), TriggerID: ptr("main"), StartedAt: now - 3*H, ScheduledAt: ptr(now - 6*H)})
	k.FlowRun(big, FlowRun{Status: "awaiting_approval", SkipReason: ptr("not_approved"), TriggerID: ptr("cmd0"), TriggerKind: "chat", StartedAt: now - 2*H, Steps: []FlowStep{{StepID: "deals", Kind: "tool", Status: "waiting", Error: ptr("This version isn't approved yet.")}}})

	noteBody := fill(worstParagraph, 1500)
	rtl := k.Flow(flowChat,
		obj("name", "تذكير الاجتماع الأسبوعي للفريق",
			"triggers", []any{obj("id", "main", "kind", "schedule", "start", "note", "source", obj("kind", "times", "times", []any{obj("time", "09:00")}))},
			"steps", []any{obj("id", "note", "kind", "tool", "tool", "mcp-notes__save_note_with_a_very_long_tool_name", "args", obj("title", "{{now.date}}", "body", noteBody))}),
		FlowOpts{PausedUntil: ptr(now + 3*D), Enabled: ptr(false), UnapprovedWrites: []any{obj("stepId", "note", "kind", "tool", "connectorId", "mcp-northwind-industries-holdings-internal-knowledge-base-prod", "tool", "save_note_with_a_very_long_tool_name", "class", "write", "args", obj("title", "{{now.date}}", "body", noteBody))}},
	)
	k.FlowRun(rtl, FlowRun{Status: "cancelled", TriggerID: ptr("main"), StartedAt: now - D, Error: ptr("The owner didn't approve this version.")})

	bills := k.Flow(flowChat, js(`{"name":"Tagihan","triggers":[{"id":"daily","kind":"schedule","start":"bills","source":{"kind":"times","times":[{"time":"09:00","label":"Cek tagihan"}]}}],"steps":[{"id":"bills","kind":"tool","tool":"mcp-ledger__list_bills","args":{"status":"unpaid"}},{"id":"per_bill","kind":"each","items":"steps.bills.data.items","where":"daysUntil(item.due) <= 3","key":"{{item.id}}:{{item.due}}","max":50,"body":"ask","next":null},{"id":"ask","kind":"checkin","text":"Tagihan {{item.name | truncate(40)}} jatuh tempo {{item.due | date}}. Udah bayar?","deadline":{"kind":"after","minutes":4320},"next":null}]}`), FlowOpts{})
	parent := k.FlowRun(bills, FlowRun{Status: "done", TriggerID: ptr("daily"), StartedAt: now - 30*MIN, Steps: []FlowStep{
		{StepID: "bills", Kind: "tool", Status: "ok"},
		{StepID: "per_bill", Kind: "each", Status: "ok", Error: ptr("30 item(s) over max 50 were dropped."), Output: js(`{"count":80,"started":50,"deduped":0,"dropped":30}`)},
	}})
	for i := int64(0); i < 20; i++ {
		v := FlowRun{Status: "done", TriggerID: ptr("daily"), ParentRunID: &parent, ItemIndex: ptr(i), StartedAt: now - 30*MIN, Trigger: obj("label", fmt.Sprintf("Tagihan %d", i+1))}
		step := FlowStep{StepID: "ask", Kind: "checkin", Status: "ok", Branch: ptr("next")}
		if i%3 != 0 {
			v.Status = "waiting"
			v.Wait = obj("kind", "checkin", "stepId", "ask", "followUps", 2, "nextFollowUpAt", now+H, "deadlineAt", now+3*D, "answers", []any{}, "askedAt", now-30*MIN)
			v.WakeAt = ptr(now + H)
			step.Status, step.Branch = "waiting", nil
		}
		v.Steps = []FlowStep{step}
		k.FlowRun(bills, v)
	}
}

// worstProactive: Palui's proactive on with a prompt at its length limit
// mentioning ten tools (some that don't resolve), items in every status with
// the longest texts and reasons, memory at its limit, a long mute list and a
// day of 40 ticks whose last one failed.
func worstProactive(k *Kit, web db.Chat) {
	now := k.Now
	agentID := k.defaultAgentID()
	cfg := proactive.Defaults()
	mentions := []string{"@gcal__get_calendar", "@mcp-j__list_chats", "@mcp-j__get_chat", "@webfetch__fetch", "@recall__search", "@notes__list_notes", "@mcp-j__a_very_long_tool_name_that_goes_on_and_on_and_on", "@gone__list_events", "@printer__print_file", "@reminders__list_reminders"}
	prompt := strings.Join(mentions, " ") + "\n\n"
	for strx.Len16(prompt) < proactive.MaxPromptChars {
		prompt += worstParagraph + "\n\n"
	}
	cfg.Prompt = strings.TrimSpace(strx.Slice16(prompt, proactive.MaxPromptChars))
	raw := must(proactive.MarshalConfig(cfg))
	k.insert("agent_proactive", col{"agent_id", agentID}, col{"enabled", true}, col{"chat_id", web.ID}, col{"config", string(raw)},
		col{"next_tick_at", now + 20*MIN}, col{"last_tick_at", now - 10*MIN}, col{"created_at", now - 7*D}, col{"updated_at", now - D})
	nudge := func(key, kind, subject, status string, at int64, snap string, extra ...col) {
		cols := []col{{"id", "ndg_" + strings.NewReplacer(":", "_", " ", "_").Replace(key)}, {"agent_id", agentID}, {"key", key}, {"kind", kind}, {"subject", subject}, {"status", status}, {"snapshot", snap}, {"created_at", at}, {"updated_at", at}}
		k.insert("nudges", append(cols, extra...)...)
	}
	text := func(s string) string { return string(must(jsonx.Marshal(proactive.Snapshot{Text: s}))) }
	longText := strx.Slice16(worstParagraph+" "+worstParagraph, proactive.MaxItemChars-1) + "…"
	longKey := strx.Slice16("wa:120363025246125486:1764052320:again:"+strings.Repeat("x", 200), 200)
	nudge("sum:morning:x", proactive.KindSumMorning, "summary", proactive.StatusSent, now-3*H, `{"date":"x"}`, col{"sent_at", now - 3*H}, col{"outbox_id", "out_fx_sum"})
	// One message at the length cap with its page link, carrying three items:
	// the page at /app/proactive/out_fx_wa.
	msg := strx.Slice16(strings.Repeat(worstParagraph+"\n\n", 8), proactive.MaxMessageChars-1) + "…\n\nTandai selesai, tunda, batal, atau kasih catatan: https://palui.example.com/app/proactive/out_fx_wa"
	k.insert("outbox", col{"id", "out_fx_wa"}, col{"chat_id", web.ID}, col{"channel", web.Channel}, col{"payload", str(obj("text", msg, "format", "plain"))}, col{"status", "sent"}, col{"attempts", 1}, col{"next_attempt_at", now - 2*H},
		col{"source", proactive.OutboxSourcePrefix + agentID}, col{"created_at", now - 2*H}, col{"sent_at", now - 2*H})
	ownerNote := strx.Slice16(strings.Repeat(worstParagraph+" ", 4), proactive.MaxOwnerNoteChars)
	nudge("wa:101:1", proactive.KindItem, "wa:101", proactive.StatusSent, now-2*H, text(longText), col{"sent_at", now - 2*H}, col{"outbox_id", "out_fx_wa"}, col{"owner_note", ownerNote})
	nudge("wa:102:1", proactive.KindItem, "wa:102", proactive.StatusSnoozed, now-90*MIN, text("أم خالد تنتظر ردك منذ الساعة التاسعة"), col{"wake_at", now + 90*MIN}, col{"sent_at", now - 2*H}, col{"outbox_id", "out_fx_wa"}, col{"owner_note", "اتصلت بها، ستأتي يوم السبت"})
	nudge("wa:104:1", proactive.KindItem, "wa:104", proactive.StatusDropped, now-80*MIN, text("Toko Sepatu Promo Akhir Tahun Diskon 90% Semua Item"), col{"reason", "model: " + within("promo broadcast from a store that repeats every week, and nobody expects an answer to it at all", 120)})
	nudge("wa:105:1", proactive.KindItem, "wa:105", proactive.StatusPending, now-40*MIN, text(worstEmail+" nunggu balasan"), col{"reason", "quiet hours"})
	nudge("wa:106:1", proactive.KindItem, "wa:106", proactive.StatusDone, now-30*MIN, text("x"), col{"sent_at", now - 2*H}, col{"outbox_id", "out_fx_wa"}, col{"reason", "owner: done"}, col{"owner_note", "🦊"})
	nudge("cal:e1:leave", proactive.KindItem, "cal:e1", proactive.StatusScheduled, now-20*MIN, text(within(worstDeck, 120)+" di "+worstLongURL), col{"wake_at", now + 3*H})
	nudge("cal:e2:start", proactive.KindItem, "cal:e2", proactive.StatusSent, now-15*MIN, text("Standup mulai 10 menit lagi"), col{"sent_at", now - 15*MIN}, col{"outbox_id", "out_fx_e2"})
	nudge("cal:e3:moved:0930", proactive.KindItem, "cal:e3", proactive.StatusSent, now-10*MIN, `{"text":"اجتماع مجلس الإدارة (Q3 report) moved to 09:30","urgent":true}`, col{"sent_at", now - 10*MIN}, col{"outbox_id", "out_fx_e3"})
	nudge("cal:e4:leave", proactive.KindItem, "cal:e4", proactive.StatusExpired, now-5*MIN, text("🦊"), col{"reason", "too late to send"})
	k.insert("nudges", col{"id", "ndg_long_key"}, col{"agent_id", agentID}, col{"key", longKey}, col{"kind", proactive.KindItem}, col{"subject", "wa:120363025246125486"}, col{"status", proactive.StatusSent}, col{"snapshot", text(longText)}, col{"sent_at", now - 4*MIN}, col{"outbox_id", "out_fx_long"}, col{"created_at", now - 4*MIN}, col{"updated_at", now - 4*MIN})
	for i, label := range []string{within("Grup Alumni SMA Negeri 1 Banjarmasin Angkatan 2009 (resmi, jangan keluar)", 120), "J", "خادم الملفات", "🦊", worstEmail} {
		k.insert("proactive_mutes", col{"agent_id", agentID}, col{"subject", fmt.Sprintf("wa:%d", 200+i)}, col{"label", label}, col{"created_at", now - int64(i+1)*D})
	}
	// Memory at its limits: the longest notes, owner, reply and model, some
	// dated, until the character budget is spent.
	noteText := strx.Slice16(worstParagraph+" "+worstParagraph, proactive.MaxNoteChars-1) + "…"
	used := 0
	for i := 0; i < proactive.MaxNotes && used+strx.Len16(noteText) <= proactive.MaxNotesChars; i++ {
		source, expires := proactive.NoteSourceOwner, any(nil)
		switch {
		case i%2 == 1:
			source, expires = proactive.NoteSourceModel, now+int64(1+i%30)*D
		case i == 4:
			source, expires = proactive.NoteSourceReply, now+int64(proactive.ReplyNoteDays)*D
		case i == 6:
			source, expires = proactive.NoteSourceOwner, now+int64(proactive.OwnerNoteDaysMax)*D
		case i == 8:
			source = proactive.NoteSourceReply // saved before replies expired
		}
		t := noteText
		if i == 1 {
			t = "J"
		} else if i == 2 {
			t = "أم خالد تفضل الرسائل الصوتية"
		}
		used += strx.Len16(t)
		k.insert("proactive_notes", col{"id", fmt.Sprintf("pmem_fx_%02d", i)}, col{"agent_id", agentID}, col{"text", t}, col{"source", source}, col{"expires_at", expires}, col{"created_at", now - int64(50-i)*H}, col{"updated_at", now - int64(50-i)*H})
	}
	for i := 0; i < 40; i++ {
		at := now - int64(i)*15*MIN
		sources, errText := `{"mentions":["gcal__get_calendar","mcp-j__list_chats"],"calls":[{"tool":"gcal__get_calendar","args":{},"hash":"0011223344556677"}],"full":true}`, any(nil)
		if i%4 == 1 {
			sources = `{"mentions":["gcal__get_calendar","mcp-j__list_chats"],"calls":[{"tool":"gcal__get_calendar","args":{},"hash":"0011223344556677"}],"full":false,"skipped":"unchanged"}`
		}
		if i == 0 {
			sources = `{"mentions":["gone__list_events"],"calls":[],"full":false}`
			errText = within("@gone__list_events "+proactive.ReasonNotFound+" @printer__print_file "+proactive.ReasonNotRead+" (401 Unauthorized from "+worstLongURL+")", 600)
		}
		k.insert("proactive_ticks", col{"id", fmt.Sprintf("ptk_%02d", i)}, col{"agent_id", agentID}, col{"started_at", at}, col{"finished_at", at + 1800}, col{"sources", sources}, col{"found", 3}, col{"sent", i % 3}, col{"tokens", 12_345 + i}, col{"error", errText})
	}
}
