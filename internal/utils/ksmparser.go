package utils

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"smart-class-schedule-analyzer/internal/models"
)

type KSMBlock struct {
	CourseLines   []string
	Credit        int
	ClassName     string
	ScheduleLines []string
	MetaFound     bool
}

var (
	ksmNumberOnlyRegex       = regexp.MustCompile(`^\d{1,2}$`)
	ksmNumberCourseRegex     = regexp.MustCompile(`^(\d{1,2})\s+([A-Z0-9]{5,}\s*-\s*.*)$`)
	ksmCourseCodeRegex       = regexp.MustCompile(`^[A-Z0-9]{5,}\s*-\s*`)
	ksmSksClassRegex         = regexp.MustCompile(`^([1-6])\s+([A-Z0-9-]+)\s*/?$`)
	ksmClassOnlyRegex        = regexp.MustCompile(`^[A-Z0-9]+(?:-[A-Z0-9]+)+\s*/?$`)
	ksmInlineSksClassRegex   = regexp.MustCompile(`^(.+?)\s+([1-6])\s+([A-Z0-9-]+)\s*/?$`)
	ksmScheduleStartRegex    = regexp.MustCompile(`(?i)(SENIN|SELASA|RABU|KAMIS|JUMAT|SABTU|MINGGU)\s*,\s*\d{1,2}:\d{2}(?::\d{2})?`)
	ksmScheduleLineRegex     = regexp.MustCompile(`(?i)^\s*(SENIN|SELASA|RABU|KAMIS|JUMAT|SABTU|MINGGU)\s*,\s*(\d{1,2}:\d{2})(?::\d{2})?\s*-\s*(\d{1,2}:\d{2})(?::\d{2})?\s*/\s*(.+?)\s*$`)
	ksmRoomParenRegex        = regexp.MustCompile(`^\(([^)]+)\)\s*(.*)$`)
	ksmMultiSpaceRegex       = regexp.MustCompile(`\s+`)
	ksmBreakBeforeNumberCode = regexp.MustCompile(`\s+(\d{1,2})\s+([A-Z0-9]{5,}\s*-)`)
	ksmBreakBeforeSchedule   = regexp.MustCompile(`(?i)\s+(SENIN|SELASA|RABU|KAMIS|JUMAT|SABTU|MINGGU)\s*,`)
)

// ParseKSMTextToSchedules mengubah teks hasil ekstraksi PDF KSM menjadi data jadwal.
// Fungsi ini mencoba beberapa versi ekstraksi PDF dan memilih hasil dengan jumlah jadwal terbanyak.
func ParseKSMTextToSchedules(text string) ([]models.Schedule, error) {
	candidates := splitKSMCandidates(text)

	var best []models.Schedule

	for _, candidate := range candidates {
		schedules := parseSingleKSMCandidate(candidate)

		if len(schedules) > len(best) {
			best = schedules
		}
	}

	if len(best) == 0 {
		return nil, errors.New("tidak ada jadwal yang berhasil dibaca dari KSM")
	}

	return best, nil
}

func splitKSMCandidates(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")

	var candidates []string
	var current strings.Builder
	hasMarker := false

	flush := func() {
		value := strings.TrimSpace(current.String())
		if value != "" {
			candidates = append(candidates, value)
		}
		current.Reset()
	}

	for _, line := range lines {
		cleanLine := strings.TrimSpace(line)

		if strings.HasPrefix(cleanLine, "__KSM_EXTRACT_") {
			hasMarker = true
			flush()
			continue
		}

		current.WriteString(line)
		current.WriteString("\n")
	}

	flush()

	if !hasMarker {
		plain := strings.TrimSpace(text)
		if plain != "" {
			candidates = append(candidates, plain)
		}
	}

	return candidates
}

func parseSingleKSMCandidate(text string) []models.Schedule {
	lines := normalizeKSMTextLines(text)

	if len(lines) == 0 {
		return nil
	}

	blocks := buildKSMBlocks(lines)

	var schedules []models.Schedule

	for _, block := range blocks {
		parsed := parseKSMBlockToSchedules(block)
		schedules = append(schedules, parsed...)
	}

	return schedules
}

func normalizeKSMTextLines(text string) []string {
	text = strings.ReplaceAll(text, "\f", "\n")
	text = ksmBreakBeforeNumberCode.ReplaceAllString(text, "\n$1 $2")
	text = ksmBreakBeforeSchedule.ReplaceAllString(text, "\n$1,")

	rawLines := strings.Split(text, "\n")
	lines := make([]string, 0, len(rawLines))

	for _, rawLine := range rawLines {
		line := cleanKSMText(rawLine)

		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "__KSM_ROW__|") {
			continue
		}

		if strings.HasPrefix(line, "__KSM_EXTRACT_") {
			continue
		}

		if isIgnoredKSMLine(line) {
			continue
		}

		lines = append(lines, line)
	}

	return lines
}

func buildKSMBlocks(lines []string) []KSMBlock {
	var blocks []KSMBlock
	var current *KSMBlock

	flushCurrent := func() {
		if current == nil {
			return
		}

		if isUsefulKSMBlock(*current) {
			blocks = append(blocks, *current)
		}
	}

	startNewBlock := func() {
		flushCurrent()
		current = &KSMBlock{}
	}

	for i := 0; i < len(lines); i++ {
		line := cleanKSMText(lines[i])
		if line == "" {
			continue
		}

		nextLine := ""
		if i+1 < len(lines) {
			nextLine = cleanKSMText(lines[i+1])
		}

		// Format nomor mata kuliah:
		// 1
		// CBK1JAB2 -
		if ksmNumberOnlyRegex.MatchString(line) {
			// Kalau sedang berada di dalam block mata kuliah dan nomor ini diikuti kelas,
			// berarti nomor ini adalah SKS, bukan nomor mata kuliah.
			//
			// Contoh hasil PDF:
			// INFORMASI
			// 2
			// IT-49-03 /
			// KAMIS, ...
			if current != nil &&
				len(current.CourseLines) > 0 &&
				!current.MetaFound &&
				isKSMClassOnlyLine(nextLine) {

				setKSMCreditAndClass(current, line, nextLine)
				i++
				continue
			}

			startNewBlock()
			continue
		}

		// Format:
		// 1 CBK1JAB2 -
		if matches := ksmNumberCourseRegex.FindStringSubmatch(line); len(matches) == 3 {
			startNewBlock()
			processKSMLine(current, matches[2])
			continue
		}

		if current == nil {
			if ksmCourseCodeRegex.MatchString(line) {
				startNewBlock()
			} else {
				continue
			}
		}

		processKSMLine(current, line)
	}

	flushCurrent()

	return blocks
}

func isUsefulKSMBlock(block KSMBlock) bool {
	return len(block.CourseLines) > 0 ||
		len(block.ScheduleLines) > 0 ||
		block.Credit > 0 ||
		block.ClassName != ""
}

func processKSMLine(block *KSMBlock, line string) {
	line = cleanKSMText(line)

	if line == "" || isIgnoredKSMLine(line) {
		return
	}

	scheduleIndexes := ksmScheduleStartRegex.FindAllStringIndex(line, -1)

	if len(scheduleIndexes) > 0 {
		prefix := cleanKSMText(line[:scheduleIndexes[0][0]])
		if prefix != "" {
			processKSMNonScheduleLine(block, prefix)
		}

		for i, index := range scheduleIndexes {
			start := index[0]
			end := len(line)

			if i+1 < len(scheduleIndexes) {
				end = scheduleIndexes[i+1][0]
			}

			scheduleLine := cleanKSMText(line[start:end])
			if scheduleLine != "" {
				block.ScheduleLines = append(block.ScheduleLines, scheduleLine)
			}
		}

		return
	}

	processKSMNonScheduleLine(block, line)
}

func processKSMNonScheduleLine(block *KSMBlock, line string) {
	line = cleanKSMText(line)

	if line == "" || isIgnoredKSMLine(line) {
		return
	}

	// Format:
	// 2 IT-49-03 /
	if matches := ksmSksClassRegex.FindStringSubmatch(line); len(matches) == 3 {
		setKSMCreditAndClass(block, matches[1], matches[2])
		return
	}

	// Format hasil ekstraksi yang kadang jadi satu baris:
	// CBK1JAB2 - PEMELIHARAAN ... 2 IT-49-03 /
	if matches := ksmInlineSksClassRegex.FindStringSubmatch(line); len(matches) == 4 {
		beforeMeta := cleanKSMText(matches[1])

		if beforeMeta != "" && !ksmNumberOnlyRegex.MatchString(beforeMeta) {
			block.CourseLines = append(block.CourseLines, beforeMeta)
		}

		setKSMCreditAndClass(block, matches[2], matches[3])
		return
	}

	// Kalau ruangan terpotong ke baris berikutnya, sambung ke jadwal terakhir.
	if block.MetaFound && len(block.ScheduleLines) > 0 {
		lastIndex := len(block.ScheduleLines) - 1
		block.ScheduleLines[lastIndex] = cleanKSMText(block.ScheduleLines[lastIndex] + " " + line)
		return
	}

	block.CourseLines = append(block.CourseLines, line)
}

func setKSMCreditAndClass(block *KSMBlock, creditText string, classText string) {
	credit, err := strconv.Atoi(strings.TrimSpace(creditText))
	if err == nil {
		block.Credit = credit
	}

	classText = strings.TrimSpace(classText)
	classText = strings.TrimSuffix(classText, "/")
	classText = cleanKSMText(classText)

	if classText != "" {
		block.ClassName = classText
	}

	block.MetaFound = true
}

func parseKSMBlockToSchedules(block KSMBlock) []models.Schedule {
	courseName := cleanKSMCourseName(strings.Join(block.CourseLines, " "))

	if courseName == "" || len(block.ScheduleLines) == 0 {
		return nil
	}

	lecturer := "-"
	if block.ClassName != "" {
		lecturer = "Kelas: " + block.ClassName
	}

	var schedules []models.Schedule

	for _, scheduleLine := range block.ScheduleLines {
		day, startTime, endTime, room, ok := parseKSMScheduleLine(scheduleLine)
		if !ok {
			continue
		}

		schedules = append(schedules, models.Schedule{
			CourseName: courseName,
			Lecturer:   lecturer,
			Day:        day,
			StartTime:  startTime,
			EndTime:    endTime,
			Room:       room,
			Credit:     block.Credit,
		})
	}

	return schedules
}

func parseKSMScheduleLine(line string) (day string, startTime string, endTime string, room string, ok bool) {
	line = cleanKSMText(line)

	matches := ksmScheduleLineRegex.FindStringSubmatch(line)
	if len(matches) != 5 {
		return "", "", "", "", false
	}

	day = normalizeKSMDay(matches[1])
	startTime = normalizeKSMClock(matches[2])
	endTime = normalizeKSMClock(matches[3])
	room = normalizeKSMRoom(matches[4])

	if day == "" || startTime == "" || endTime == "" || room == "" {
		return "", "", "", "", false
	}

	return day, startTime, endTime, room, true
}

func cleanKSMCourseName(name string) string {
	name = cleanKSMText(name)
	name = ksmCourseCodeRegex.ReplaceAllString(name, "")
	name = strings.TrimSpace(name)
	name = strings.Trim(name, "- ")
	name = cleanKSMText(name)

	return name
}

func normalizeKSMDay(day string) string {
	switch strings.ToUpper(strings.TrimSpace(day)) {
	case "SENIN":
		return "Senin"
	case "SELASA":
		return "Selasa"
	case "RABU":
		return "Rabu"
	case "KAMIS":
		return "Kamis"
	case "JUMAT":
		return "Jumat"
	case "SABTU":
		return "Sabtu"
	case "MINGGU":
		return "Minggu"
	default:
		return ""
	}
}

func normalizeKSMClock(clock string) string {
	parts := strings.Split(clock, ":")
	if len(parts) < 2 {
		return ""
	}

	hour, err := strconv.Atoi(parts[0])
	if err != nil {
		return ""
	}

	minute := strings.TrimSpace(parts[1])
	if len(minute) != 2 {
		return ""
	}

	return fmt.Sprintf("%02d:%s", hour, minute)
}

func normalizeKSMRoom(rawRoom string) string {
	room := cleanKSMText(rawRoom)

	if room == "" {
		return ""
	}

	if matches := ksmRoomParenRegex.FindStringSubmatch(room); len(matches) == 3 {
		roomCode := cleanKSMText(matches[1])
		roomName := cleanKSMText(matches[2])

		if roomCode != "" && roomName != "" {
			return roomCode + " - " + roomName
		}

		if roomCode != "" {
			return roomCode
		}
	}

	return room
}

func cleanKSMText(value string) string {
	value = strings.TrimSpace(value)
	value = ksmMultiSpaceRegex.ReplaceAllString(value, " ")
	return value
}

func isKSMClassOnlyLine(line string) bool {
	line = cleanKSMText(line)
	return ksmClassOnlyRegex.MatchString(line)
}

func isIgnoredKSMLine(line string) bool {
	lower := strings.ToLower(cleanKSMText(line))

	if lower == "" {
		return true
	}

	ignoredContains := []string{
		"kartu studi mahasiswa",
		"nama :",
		"nim :",
		"program studi",
		"semester :",
		"angkatan / kelas",
		"kelas peminatan",
		"dosen wali",
		"no. mata kuliah sks",
		"kelas / kelas",
		"peminatan",
		"jadwal",
		"total sks",
		"bandung,",
		"manager bagian administrasi akademik",
		"bukti pengambilan mata kuliah",
		"pengubahan atau pemalsuan",
		"ksm ini hanya berlaku",
		"ksm versi ke-",
		"dicetak ulang",
	}

	for _, ignored := range ignoredContains {
		if strings.Contains(lower, ignored) {
			return true
		}
	}

	ignoredExact := []string{
		"no",
		"no.",
		"mata kuliah",
		"sks",
		"kelas",
		":",
	}

	for _, ignored := range ignoredExact {
		if lower == ignored {
			return true
		}
	}

	return false
}