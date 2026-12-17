package telegram

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

// Categories of admin notifications; each admin turns them on or off.
const (
	CatTasks     = "tasks"     // tasks created, edited, done, deleted, comments
	CatPlanning  = "planning"  // tasks moved to another day
	CatProjects  = "projects"  // projects, stages, client links
	CatMoney     = "money"     // payments, monthly charges, partner settlements
	CatClients   = "clients"   // client proposals and questions, replies, client records
	CatFiles     = "files"     // uploads and deletions
	CatReminders = "reminders" // morning summary, late tasks, overdue payments
)

// Categories lists every category, in the order the settings page shows them.
var Categories = []string{CatTasks, CatPlanning, CatProjects, CatMoney, CatClients, CatFiles, CatReminders}

// L is a template argument that depends on the reader's language.
type L func(lang string) string

// Date is a YYYY-MM-DD template argument, shown as 18.12.2026; empty shows "—".
type Date string

// Money is an amount template argument.
type Money struct {
	Cents    int64
	Currency string
}

// Activity tells admins that someone changed something in the app. by is the
// admin who did it; key names a template in texts, filled with args.
func (n *Notifier) Activity(by store.User, category, key string, args ...any) {
	n.async(func(ctx context.Context) {
		n.fanOut(ctx, n.admins(ctx, by.ID, category), func(l string) string {
			return fmt.Sprintf("👤 <i>%s</i>\n", esc(by.Name)) + render(l, key, args)
		})
	})
}

func render(l, key string, args []any) string {
	out := make([]any, len(args))
	for i, a := range args {
		switch v := a.(type) {
		case string:
			out[i] = esc(v)
		case L:
			out[i] = esc(v(l))
		case Date:
			out[i] = formatDate(string(v))
		case *string:
			if v == nil {
				out[i] = "—"
			} else {
				out[i] = formatDate(*v)
			}
		case Money:
			out[i] = FormatMoney(v.Cents, v.Currency)
		default:
			out[i] = a
		}
	}
	return fmt.Sprintf(text(l, key), out...)
}

func formatDate(s string) string {
	if s == "" {
		return "—"
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return esc(s)
	}
	return t.Format("02.01.2006")
}

// Word returns a translated word (status, kind ...) for use as an L argument.
func Word(key string) L {
	return func(l string) string {
		if w, ok := words[l][key]; ok {
			return w
		}
		if w, ok := words["ro"][key]; ok {
			return w
		}
		return key
	}
}

// Stage returns a translated stage name for use as an L argument.
func Stage(stage string) L { return func(l string) string { return stageName(l, stage) } }

var words = map[string]map[string]string{
	"ro": {
		"todo": "De făcut", "in_progress": "În lucru", "done": "Gata", "proposed": "Propus", "rejected": "Respins",
		"active": "Activ", "paused": "Pe pauză",
		"client": "Client", "partner": "Partener",
		"contract": "Contract", "tz": "TZ", "attachment": "Fișier",
		"receive": "primim", "owe": "îi dăm", "nobody": "nimeni", "per_month": "pe lună", "no_project": "înțelegere generală",
	},
	"ru": {
		"todo": "К выполнению", "in_progress": "В работе", "done": "Готово", "proposed": "Предложено", "rejected": "Отклонено",
		"active": "Активный", "paused": "На паузе",
		"client": "Клиент", "partner": "Партнёр",
		"contract": "Договор", "tz": "ТЗ", "attachment": "Файл",
		"receive": "получаем", "owe": "платим ему", "nobody": "никто", "per_month": "в месяц", "no_project": "общая договорённость",
	},
	"en": {
		"todo": "To do", "in_progress": "In progress", "done": "Done", "proposed": "Proposed", "rejected": "Rejected",
		"active": "Active", "paused": "Paused",
		"client": "Client", "partner": "Partner",
		"contract": "Contract", "tz": "Spec", "attachment": "File",
		"receive": "we receive", "owe": "we pay", "nobody": "nobody", "per_month": "per month", "no_project": "general deal",
	},
}

func init() {
	for lang, m := range activityTexts {
		for k, v := range m {
			texts[lang][k] = v
		}
	}
}

var activityTexts = map[string]map[string]string{
	"ro": {
		"task_created":     "🆕 <b>Task nou</b> în <b>%s</b>:\n%s",
		"task_done":        "✅ <b>Task finalizat</b> în <b>%s</b>:\n%s",
		"task_status":      "🔄 Task în <b>%s</b>: %s\nStatut: %s → <b>%s</b>",
		"task_stage":       "🧩 Task în <b>%s</b>: %s\nEtapa: %s → <b>%s</b>",
		"task_moved":       "📅 <b>Task mutat</b> în <b>%s</b>: %s\nDe pe %s pe <b>%s</b>",
		"task_assigned":    "👤 Task în <b>%s</b>: %s\nResponsabil: <b>%s</b>",
		"task_deadline":    "⏳ Task în <b>%s</b>: %s\nTermen: %s → <b>%s</b>",
		"task_edited":      "✏️ <b>Task modificat</b> în <b>%s</b>: %s",
		"task_deleted":     "🗑 <b>Task șters</b> în <b>%s</b>: %s",
		"task_comment":     "💬 Comentariu la taskul <b>%s</b> (%s):\n%s",
		"project_created":  "📁 <b>Proiect nou</b>: <b>%s</b>",
		"project_stage":    "🚀 Proiectul <b>%s</b> a trecut la etapa <b>%s</b>",
		"project_status":   "📁 Proiectul <b>%s</b>: statut <b>%s</b>",
		"project_edited":   "✏️ <b>Proiect modificat</b>: <b>%s</b>",
		"project_deleted":  "🗑 <b>Proiect șters</b>: <b>%s</b>",
		"share_created":    "🔗 Link nou pentru client în <b>%s</b>",
		"share_revoked":    "🔗 Link de client dezactivat în <b>%s</b>",
		"payment_added":    "💰 <b>Plată primită</b> în <b>%s</b>: <b>%s</b> (%s)",
		"payment_deleted":  "💰 Plată ștearsă în <b>%s</b>: %s",
		"month_paid":       "💰 <b>Lună achitată</b> în <b>%s</b>: %s, luna %s — <b>%s</b>",
		"charge_added":     "🔁 <b>Plată lunară nouă</b> în <b>%s</b>: %s, %s/lună",
		"charge_edited":    "🔁 Plata lunară %s din <b>%s</b> a fost modificată",
		"charge_stopped":   "🔁 Plata lunară %s din <b>%s</b> a fost oprită (ultima lună: %s)",
		"charge_deleted":   "🔁 Plata lunară %s din <b>%s</b> a fost ștearsă",
		"deal_added":       "🤝 <b>Partener adăugat</b> la <b>%s</b>: %s — %s",
		"deal_edited":      "🤝 Înțelegerea cu %s în <b>%s</b> s-a schimbat: %s",
		"deal_deleted":     "🤝 Partenerul %s a fost scos din <b>%s</b>",
		"deal_received":    "🤝 <b>Primit de la %s</b> pentru <b>%s</b>: <b>%s</b>",
		"deal_paid":        "🤝 <b>Plătit lui %s</b> pentru <b>%s</b>: <b>%s</b>",
		"deal_pay_deleted": "🤝 Plată cu %s ștearsă în <b>%s</b>: %s",
		"client_created":   "👥 %s nou: <b>%s</b>",
		"client_edited":    "👥 Date modificate: <b>%s</b>",
		"client_deleted":   "👥 Șters: <b>%s</b>",
		"account_invited":  "🔑 Invitație de cont creată pentru <b>%s</b>",
		"reply_client":     "💬 <b>Răspuns către client</b> în <b>%s</b>:\n%s",
		"file_uploaded":    "📎 <b>Fișier încărcat</b> în <b>%s</b> (%s): %s",
		"file_deleted":     "📎 Fișier șters: %s",
	},
	"ru": {
		"task_created":     "🆕 <b>Новая задача</b> в <b>%s</b>:\n%s",
		"task_done":        "✅ <b>Задача выполнена</b> в <b>%s</b>:\n%s",
		"task_status":      "🔄 Задача в <b>%s</b>: %s\nСтатус: %s → <b>%s</b>",
		"task_stage":       "🧩 Задача в <b>%s</b>: %s\nЭтап: %s → <b>%s</b>",
		"task_moved":       "📅 <b>Задача перенесена</b> в <b>%s</b>: %s\nС %s на <b>%s</b>",
		"task_assigned":    "👤 Задача в <b>%s</b>: %s\nОтветственный: <b>%s</b>",
		"task_deadline":    "⏳ Задача в <b>%s</b>: %s\nСрок: %s → <b>%s</b>",
		"task_edited":      "✏️ <b>Задача изменена</b> в <b>%s</b>: %s",
		"task_deleted":     "🗑 <b>Задача удалена</b> в <b>%s</b>: %s",
		"task_comment":     "💬 Комментарий к задаче <b>%s</b> (%s):\n%s",
		"project_created":  "📁 <b>Новый проект</b>: <b>%s</b>",
		"project_stage":    "🚀 Проект <b>%s</b> перешёл на этап <b>%s</b>",
		"project_status":   "📁 Проект <b>%s</b>: статус <b>%s</b>",
		"project_edited":   "✏️ <b>Проект изменён</b>: <b>%s</b>",
		"project_deleted":  "🗑 <b>Проект удалён</b>: <b>%s</b>",
		"share_created":    "🔗 Новая ссылка для клиента в <b>%s</b>",
		"share_revoked":    "🔗 Ссылка клиента отключена в <b>%s</b>",
		"payment_added":    "💰 <b>Получен платёж</b> в <b>%s</b>: <b>%s</b> (%s)",
		"payment_deleted":  "💰 Платёж удалён в <b>%s</b>: %s",
		"month_paid":       "💰 <b>Месяц оплачен</b> в <b>%s</b>: %s, месяц %s — <b>%s</b>",
		"charge_added":     "🔁 <b>Новый ежемесячный платёж</b> в <b>%s</b>: %s, %s/мес.",
		"charge_edited":    "🔁 Ежемесячный платёж %s в <b>%s</b> изменён",
		"charge_stopped":   "🔁 Ежемесячный платёж %s в <b>%s</b> остановлен (последний месяц: %s)",
		"charge_deleted":   "🔁 Ежемесячный платёж %s в <b>%s</b> удалён",
		"deal_added":       "🤝 <b>Партнёр добавлен</b> в <b>%s</b>: %s — %s",
		"deal_edited":      "🤝 Условия с %s в <b>%s</b> изменены: %s",
		"deal_deleted":     "🤝 Партнёр %s убран из <b>%s</b>",
		"deal_received":    "🤝 <b>Получено от %s</b> за <b>%s</b>: <b>%s</b>",
		"deal_paid":        "🤝 <b>Выплачено %s</b> за <b>%s</b>: <b>%s</b>",
		"deal_pay_deleted": "🤝 Платёж с %s удалён в <b>%s</b>: %s",
		"client_created":   "👥 %s добавлен: <b>%s</b>",
		"client_edited":    "👥 Данные изменены: <b>%s</b>",
		"client_deleted":   "👥 Удалён: <b>%s</b>",
		"account_invited":  "🔑 Создано приглашение в аккаунт для <b>%s</b>",
		"reply_client":     "💬 <b>Ответ клиенту</b> в <b>%s</b>:\n%s",
		"file_uploaded":    "📎 <b>Файл загружен</b> в <b>%s</b> (%s): %s",
		"file_deleted":     "📎 Файл удалён: %s",
	},
	"en": {
		"task_created":     "🆕 <b>New task</b> in <b>%s</b>:\n%s",
		"task_done":        "✅ <b>Task done</b> in <b>%s</b>:\n%s",
		"task_status":      "🔄 Task in <b>%s</b>: %s\nStatus: %s → <b>%s</b>",
		"task_stage":       "🧩 Task in <b>%s</b>: %s\nStage: %s → <b>%s</b>",
		"task_moved":       "📅 <b>Task moved</b> in <b>%s</b>: %s\nFrom %s to <b>%s</b>",
		"task_assigned":    "👤 Task in <b>%s</b>: %s\nAssignee: <b>%s</b>",
		"task_deadline":    "⏳ Task in <b>%s</b>: %s\nDeadline: %s → <b>%s</b>",
		"task_edited":      "✏️ <b>Task edited</b> in <b>%s</b>: %s",
		"task_deleted":     "🗑 <b>Task deleted</b> in <b>%s</b>: %s",
		"task_comment":     "💬 Comment on task <b>%s</b> (%s):\n%s",
		"project_created":  "📁 <b>New project</b>: <b>%s</b>",
		"project_stage":    "🚀 Project <b>%s</b> moved to stage <b>%s</b>",
		"project_status":   "📁 Project <b>%s</b>: status <b>%s</b>",
		"project_edited":   "✏️ <b>Project edited</b>: <b>%s</b>",
		"project_deleted":  "🗑 <b>Project deleted</b>: <b>%s</b>",
		"share_created":    "🔗 New client link in <b>%s</b>",
		"share_revoked":    "🔗 Client link revoked in <b>%s</b>",
		"payment_added":    "💰 <b>Payment received</b> in <b>%s</b>: <b>%s</b> (%s)",
		"payment_deleted":  "💰 Payment deleted in <b>%s</b>: %s",
		"month_paid":       "💰 <b>Month paid</b> in <b>%s</b>: %s, month %s — <b>%s</b>",
		"charge_added":     "🔁 <b>New monthly charge</b> in <b>%s</b>: %s, %s/month",
		"charge_edited":    "🔁 Monthly charge %s in <b>%s</b> was changed",
		"charge_stopped":   "🔁 Monthly charge %s in <b>%s</b> was stopped (last month: %s)",
		"charge_deleted":   "🔁 Monthly charge %s in <b>%s</b> was deleted",
		"deal_added":       "🤝 <b>Partner added</b> to <b>%s</b>: %s — %s",
		"deal_edited":      "🤝 The deal with %s in <b>%s</b> changed: %s",
		"deal_deleted":     "🤝 Partner %s was removed from <b>%s</b>",
		"deal_received":    "🤝 <b>Received from %s</b> for <b>%s</b>: <b>%s</b>",
		"deal_paid":        "🤝 <b>Paid to %s</b> for <b>%s</b>: <b>%s</b>",
		"deal_pay_deleted": "🤝 Payment with %s deleted in <b>%s</b>: %s",
		"client_created":   "👥 New %s: <b>%s</b>",
		"client_edited":    "👥 Details changed: <b>%s</b>",
		"client_deleted":   "👥 Deleted: <b>%s</b>",
		"account_invited":  "🔑 Account invite created for <b>%s</b>",
		"reply_client":     "💬 <b>Reply to the client</b> in <b>%s</b>:\n%s",
		"file_uploaded":    "📎 <b>File uploaded</b> in <b>%s</b> (%s): %s",
		"file_deleted":     "📎 File deleted: %s",
	},
}

// FormatPercent renders 40 as "40" and 12.5 as "12.5".
func FormatPercent(p float64) string {
	return strconv.FormatFloat(p, 'f', -1, 64)
}
