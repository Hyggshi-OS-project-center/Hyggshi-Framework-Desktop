//go:build linux

package hfd

// backend_linux.go — GTK3 + WebKitGTK 4.1 backend for Linux.
//
// All C code lives in this single file (CGo constraint: each import "C" block
// creates an isolated C compilation unit). The Go code wrapping it is organized
// into clear sections.

/*
#cgo pkg-config: webkit2gtk-4.1

#include <gtk/gtk.h>
#include <webkit2/webkit2.h>
#include <jsc/jsc.h>
#include <stdlib.h>
#include <stdint.h>

// ── Go callbacks (exported from Go) ──────────────────────────────────────

extern void hfdGoOnScriptMessage(char *payload, char *uri, void *jscCtx, void *reply);
extern void hfdGoOnSchemeRequest(void *request);
extern void hfdGoOnPump(void);
extern void hfdGoOnWindowClosed(void);
extern void hfdGoOnMenu(char *action);

// ── C helper: forward declarations ───────────────────────────────────────

static void hfdApplyMenu(GtkWidget *box, const char *serialized); // fwd

// ── C global state ───────────────────────────────────────────────────────

static GtkWidget                *hfdWin     = NULL;
static WebKitWebView            *hfdView    = NULL;
static WebKitUserContentManager *hfdUcm     = NULL;
static GtkWidget                *hfdBox     = NULL; // vbox: menu + webview
static GtkWidget                *hfdMenuBar = NULL; // replaceable

// ── Callbacks ────────────────────────────────────────────────────────────

static void hfdWindowDestroy(GtkWidget *w, gpointer data) {
	hfdGoOnWindowClosed();
	gtk_main_quit();
}

static void hfdSchemeRequestCallback(WebKitURISchemeRequest *request, gpointer data) {
	hfdGoOnSchemeRequest((void *)request);
}

// Parse newline-joined strings into a NULL-terminated gchar** array.
static gchar **hfdParseLines(const char *joined) {
	GPtrArray *arr = g_ptr_array_new_with_free_func(g_free);
	const char *p = joined;
	while (p != NULL && *p != '\0') {
		const char *nl = strchr(p, '\n');
		size_t len = nl ? (size_t)(nl - p) : strlen(p);
		if (len > 0) {
			g_ptr_array_add(arr, g_strndup(p, len));
		}
		p = nl ? nl + 1 : NULL;
	}
	g_ptr_array_add(arr, NULL);
	return (gchar **)g_ptr_array_free(arr, FALSE);
}

// Create a user script with origin allow-list for capability injection.
static WebKitUserScript *hfdNewRuntimeScript(const char *src, const char *patternsJoined) {
	gchar **allowList = hfdParseLines(patternsJoined);
	WebKitUserScript *rs = webkit_user_script_new(
		src,
		WEBKIT_USER_CONTENT_INJECT_ALL_FRAMES,
		WEBKIT_USER_SCRIPT_INJECT_AT_DOCUMENT_START,
		(const gchar *const *)allowList,
		NULL);
	g_strfreev(allowList);
	return rs;
}

// IPC: script-message-with-reply-received::hfd — the JS promise outlives
// this callback because we ref reply + JSCContext.
static gboolean hfdScriptMessageCallback(WebKitUserContentManager *manager,
                                         JSCValue *value,
                                         WebKitScriptMessageReply *reply,
                                         gpointer user) {
	JSCContext *ctx     = jsc_value_get_context(value);
	char       *payload = jsc_value_to_string(value);
	gchar      *uri     = g_strdup(webkit_web_view_get_uri(hfdView));

	webkit_script_message_reply_ref(reply);
	g_object_ref((GObject *)ctx);
	hfdGoOnScriptMessage(payload, uri, (void *)ctx, (void *)reply);
	return TRUE;
}

// Pump timer: drain Go tasks on the GTK main thread.
static gboolean hfdPumpCallback(gpointer data) {
	hfdGoOnPump();
	return G_SOURCE_CONTINUE;
}

// ── Bootstrap ────────────────────────────────────────────────────────────

static WebKitWebView *hfdBootstrap(int width, int height, const char *title, int devtools,
                                   int frameless,
                                   const char *runtimeSrc, const char *devURL,
                                   const char *menuSerialized, const char *allowListJoined) {
	gtk_init(NULL, NULL);

	hfdWin = gtk_window_new(GTK_WINDOW_TOPLEVEL);
	if (frameless) {
		gtk_window_set_decorated(GTK_WINDOW(hfdWin), FALSE);
	}
	gtk_window_set_title(GTK_WINDOW(hfdWin), title);
	gtk_window_set_default_size(GTK_WINDOW(hfdWin), width, height);
	gtk_window_set_position(GTK_WINDOW(hfdWin), GTK_WIN_POS_CENTER);

	hfdView = WEBKIT_WEB_VIEW(webkit_web_view_new());
	hfdUcm  = webkit_web_view_get_user_content_manager(hfdView);

	if (devtools) {
		webkit_settings_set_enable_developer_extras(webkit_web_view_get_settings(hfdView), TRUE);
		webkit_settings_set_enable_write_console_messages_to_stdout(
			webkit_web_view_get_settings(hfdView), TRUE);
	}

	// IPC JS→Go: postMessage returns a real Promise.
	webkit_user_content_manager_register_script_message_handler_with_reply(hfdUcm, "hfd", NULL);
	g_signal_connect(hfdUcm, "script-message-with-reply-received::hfd",
	                 G_CALLBACK(hfdScriptMessageCallback), NULL);

	// Inject the hfd.js runtime (DOCUMENT_START) — bridge = capability.
	if (runtimeSrc != NULL) {
		WebKitUserScript *rs = hfdNewRuntimeScript(runtimeSrc, allowListJoined);
		webkit_user_content_manager_add_script(hfdUcm, rs);
		webkit_user_script_unref(rs);
	}

	// Register the hfd:// custom scheme.
	webkit_web_context_register_uri_scheme(webkit_web_view_get_context(hfdView),
	                                       "hfd", hfdSchemeRequestCallback, NULL, NULL);

	hfdBox = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
	gtk_container_add(GTK_CONTAINER(hfdWin), hfdBox);

	// Menu bar (if configured).
	if (menuSerialized != NULL && menuSerialized[0] != '\0') {
		hfdApplyMenu(hfdBox, menuSerialized);
	}

	gtk_box_pack_start(GTK_BOX(hfdBox), GTK_WIDGET(hfdView), TRUE, TRUE, 0);
	gtk_widget_show_all(GTK_WIDGET(hfdWin));

	if (devURL != NULL && devURL[0] != '\0') {
		webkit_web_view_load_uri(hfdView, devURL);
	} else {
		webkit_web_view_load_uri(hfdView, "hfd://app/index.html");
	}

	g_signal_connect(hfdWin, "destroy", G_CALLBACK(hfdWindowDestroy), NULL);
	g_timeout_add(10, hfdPumpCallback, NULL);

	return hfdView;
}

// ── JS evaluation ────────────────────────────────────────────────────────

static void hfdEvaluate(void *view, const char *script, gssize length) {
	webkit_web_view_evaluate_javascript(WEBKIT_WEB_VIEW(view), script, length,
	                                    NULL, NULL, NULL, NULL, NULL);
}

// ── Scheme request helpers ───────────────────────────────────────────────

static void hfdFinishRequest(void *request, void *data, gssize length, const char *mime) {
	GInputStream *stream;
	if (length > 0) {
		gchar *copy = g_memdup2(data, length);
		stream = g_memory_input_stream_new_from_data(copy, length, (GDestroyNotify)g_free);
	} else {
		stream = g_memory_input_stream_new();
	}
	webkit_uri_scheme_request_finish(WEBKIT_URI_SCHEME_REQUEST(request), stream, length, mime);
}

static const char *hfdRequestGetURI(void *request) {
	return webkit_uri_scheme_request_get_uri(WEBKIT_URI_SCHEME_REQUEST(request));
}

// ── IPC reply helpers ────────────────────────────────────────────────────

static void hfdReplyJSON(void *reply, void *jscCtx, const char *json) {
	JSCContext *ctx = JSC_CONTEXT(jscCtx);
	JSCValue   *v   = jsc_value_new_from_json(ctx, json);
	if (v != NULL) {
		webkit_script_message_reply_return_value(reply, v);
	} else {
		webkit_script_message_reply_return_error_message(reply, "hfd: invalid json reply");
	}
	webkit_script_message_reply_unref(((WebKitScriptMessageReply *)reply));
	g_object_unref((GObject *)ctx);
}

static void hfdReplyError(void *reply, void *jscCtx, const char *message) {
	webkit_script_message_reply_return_error_message(reply, message);
	webkit_script_message_reply_unref(((WebKitScriptMessageReply *)reply));
	g_object_unref((GObject *)jscCtx);
}

static void hfdReleaseScriptReply(void *reply, void *jscCtx) {
	webkit_script_message_reply_unref(((WebKitScriptMessageReply *)reply));
	g_object_unref((GObject *)jscCtx);
}

// ── Window management ────────────────────────────────────────────────────

static void hfdCloseWindow(void) {
	if (hfdWin != NULL) {
		gtk_widget_destroy(hfdWin);
	}
}

static void hfdSetTitle(const char *title) {
	if (hfdWin != NULL) {
		gtk_window_set_title(GTK_WINDOW(hfdWin), title);
	}
}

static void hfdWindowMinimize(void) {
	if (hfdWin != NULL) {
		gtk_window_iconify(GTK_WINDOW(hfdWin));
	}
}

static void hfdWindowMaximize(void) {
	if (hfdWin != NULL) {
		gtk_window_maximize(GTK_WINDOW(hfdWin));
	}
}

static void hfdWindowUnmaximize(void) {
	if (hfdWin != NULL) {
		gtk_window_unmaximize(GTK_WINDOW(hfdWin));
	}
}

static int hfdWindowIsMaximized(void) {
	if (hfdWin == NULL) return 0;
	return gtk_window_is_maximized(GTK_WINDOW(hfdWin)) ? 1 : 0;
}

static int hfdWindowToggleMaximize(void) {
	if (hfdWin == NULL) return 0;
	if (gtk_window_is_maximized(GTK_WINDOW(hfdWin))) {
		gtk_window_unmaximize(GTK_WINDOW(hfdWin));
		return 0;
	} else {
		gtk_window_maximize(GTK_WINDOW(hfdWin));
		return 1;
	}
}

static void hfdWindowStartDrag(void) {
	if (hfdWin == NULL) return;
	GdkDisplay *display = gdk_display_get_default();
	if (display == NULL) return;
	GdkSeat *seat = gdk_display_get_default_seat(display);
	GdkDevice *pointer = (seat != NULL) ? gdk_seat_get_pointer(seat) : NULL;
	int x = 0, y = 0;
	if (pointer != NULL) {
		gdk_device_get_position(pointer, NULL, &x, &y);
	}
	gtk_window_begin_move_drag(GTK_WINDOW(hfdWin), 1, x, y, gtk_get_current_event_time());
}

// ── Clipboard ────────────────────────────────────────────────────────────

static void hfdClipboardSet(const char *text) {
	gtk_clipboard_set_text(gtk_clipboard_get(GDK_SELECTION_CLIPBOARD), text, (gint)strlen(text));
}

static char *hfdClipboardGet(void) {
	return gtk_clipboard_wait_for_text(gtk_clipboard_get(GDK_SELECTION_CLIPBOARD));
}

// ── Menu bar ─────────────────────────────────────────────────────────────

extern void hfdGoOnMenu(char *action);

static void hfdMenuItemActivate(GtkMenuItem *self, gpointer data) {
	hfdGoOnMenu((char *)data);
}

static void hfdApplyMenu(GtkWidget *box, const char *serialized) {
	if (hfdMenuBar != NULL) {
		gtk_widget_destroy(hfdMenuBar);
		hfdMenuBar = NULL;
	}
	if (serialized == NULL || serialized[0] == '\0') {
		return;
	}

	const char *nl = strchr(serialized, '\n');
	size_t labelLen = nl ? (size_t)(nl - serialized) : strlen(serialized);
	gchar *menuLabel = g_strndup(serialized, labelLen);

	GtkWidget *bar    = gtk_menu_bar_new();
	GtkWidget *parent = gtk_menu_item_new_with_label(menuLabel);
	GtkWidget *sub    = gtk_menu_new();
	gtk_menu_item_set_submenu(GTK_MENU_ITEM(parent), sub);
	gtk_menu_shell_append(GTK_MENU_SHELL(bar), parent);

	const char *p = (nl != NULL) ? nl + 1 : NULL;
	while (p != NULL && *p != '\0') {
		const char *next = strchr(p, '\n');
		size_t lineLen = next ? (size_t)(next - p) : strlen(p);
		gchar *line = g_strndup(p, lineLen);
		gchar **parts = g_strsplit(line, "\x1f", 2);
		if (g_strv_length(parts) == 2) {
			GtkWidget *it = gtk_menu_item_new_with_label(parts[0]);
			g_signal_connect_data(it, "activate", G_CALLBACK(hfdMenuItemActivate),
			                      g_strdup(parts[1]), (GClosureNotify)g_free, 0);
			gtk_menu_shell_append(GTK_MENU_SHELL(sub), it);
		}
		g_strfreev(parts);
		g_free(line);
		if (next == NULL) break;
		p = next + 1;
	}

	g_free(menuLabel);
	gtk_box_pack_start(GTK_BOX(box), bar, FALSE, FALSE, 0);
	gtk_box_reorder_child(GTK_BOX(box), bar, 0);
	gtk_widget_show_all(bar);
	hfdMenuBar = bar;
}

// ── File dialogs ─────────────────────────────────────────────────────────

static void hfdAddFilters(GtkFileChooser *chooser, const char *serialized) {
	if (serialized == NULL || serialized[0] == '\0') return;
	const char *p = serialized;
	while (p != NULL && *p != '\0') {
		const char *nl = strchr(p, '\n');
		size_t lineLen = nl ? (size_t)(nl - p) : strlen(p);
		gchar *line = g_strndup(p, lineLen);
		gchar **parts = g_strsplit(line, "\t", 2);
		if (g_strv_length(parts) == 2) {
			GtkFileFilter *filter = gtk_file_filter_new();
			gtk_file_filter_set_name(filter, parts[0]);
			gchar **pats = g_strsplit(parts[1], ",", -1);
			for (int i = 0; pats[i] != NULL; i++) {
				if (pats[i][0] != '\0') {
					gtk_file_filter_add_pattern(filter, pats[i]);
				}
			}
			g_strfreev(pats);
			gtk_file_chooser_add_filter(chooser, filter);
		}
		g_strfreev(parts);
		g_free(line);
		if (nl == NULL) break;
		p = nl + 1;
	}
}

static char *hfdDialogOpenFile(const char *title, const char *filters, const char *startDir) {
	GtkWidget *dlg = gtk_file_chooser_dialog_new(
		title, GTK_WINDOW(hfdWin), GTK_FILE_CHOOSER_ACTION_OPEN,
		"_Cancel", GTK_RESPONSE_CANCEL, "_Open", GTK_RESPONSE_ACCEPT, NULL);

	hfdAddFilters(GTK_FILE_CHOOSER(dlg), filters);
	if (startDir != NULL && startDir[0] != '\0') {
		gtk_file_chooser_set_current_folder(GTK_FILE_CHOOSER(dlg), startDir);
	}

	char *result = NULL;
	if (gtk_dialog_run(GTK_DIALOG(dlg)) == GTK_RESPONSE_ACCEPT) {
		result = gtk_file_chooser_get_filename(GTK_FILE_CHOOSER(dlg));
	}
	gtk_widget_destroy(dlg);
	return result;
}

static char *hfdDialogOpenFolder(const char *title, const char *startDir) {
	GtkWidget *dlg = gtk_file_chooser_dialog_new(
		title, GTK_WINDOW(hfdWin), GTK_FILE_CHOOSER_ACTION_SELECT_FOLDER,
		"_Cancel", GTK_RESPONSE_CANCEL, "_Select", GTK_RESPONSE_ACCEPT, NULL);

	if (startDir != NULL && startDir[0] != '\0') {
		gtk_file_chooser_set_current_folder(GTK_FILE_CHOOSER(dlg), startDir);
	}

	char *result = NULL;
	if (gtk_dialog_run(GTK_DIALOG(dlg)) == GTK_RESPONSE_ACCEPT) {
		result = gtk_file_chooser_get_filename(GTK_FILE_CHOOSER(dlg));
	}
	gtk_widget_destroy(dlg);
	return result;
}

static char *hfdDialogSaveFile(const char *title, const char *suggested) {
	GtkWidget *dlg = gtk_file_chooser_dialog_new(
		title, GTK_WINDOW(hfdWin), GTK_FILE_CHOOSER_ACTION_SAVE,
		"_Cancel", GTK_RESPONSE_CANCEL, "_Save", GTK_RESPONSE_ACCEPT, NULL);

	gtk_file_chooser_set_do_overwrite_confirmation(GTK_FILE_CHOOSER(dlg), TRUE);
	if (suggested != NULL && suggested[0] != '\0') {
		gtk_file_chooser_set_current_name(GTK_FILE_CHOOSER(dlg), suggested);
	}

	char *result = NULL;
	if (gtk_dialog_run(GTK_DIALOG(dlg)) == GTK_RESPONSE_ACCEPT) {
		result = gtk_file_chooser_get_filename(GTK_FILE_CHOOSER(dlg));
	}
	gtk_widget_destroy(dlg);
	return result;
}

// level: 0=info 1=warning 2=error 3=question(yes/no)
static int hfdDialogMessage(const char *title, const char *message, int level) {
	GtkMessageType t    = GTK_MESSAGE_INFO;
	GtkButtonsType btns = GTK_BUTTONS_OK;
	switch (level) {
		case 1: t = GTK_MESSAGE_WARNING; break;
		case 2: t = GTK_MESSAGE_ERROR; break;
		case 3: t = GTK_MESSAGE_QUESTION; btns = GTK_BUTTONS_YES_NO; break;
	}
	GtkWidget *dlg = gtk_message_dialog_new(GTK_WINDOW(hfdWin), GTK_DIALOG_MODAL,
	                                        t, btns, "%s", message);
	gtk_window_set_title(GTK_WINDOW(dlg), title);
	int resp = gtk_dialog_run(GTK_DIALOG(dlg));
	gtk_widget_destroy(dlg);
	return (resp == GTK_RESPONSE_OK || resp == GTK_RESPONSE_ACCEPT || resp == GTK_RESPONSE_YES) ? 1 : 0;
}
*/
import "C"

import (
	_ "embed"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"unsafe"
)

//go:embed runtime/hfd.js
var runtimeJS []byte

// ── engine struct ────────────────────────────────────────────────────────

// scriptMsg is an IPC call received from JS (reply + JSCContext already ref'd).
type scriptMsg struct {
	payload string
	pageURI string
	jscCtx  unsafe.Pointer
	reply   unsafe.Pointer
}

// engine is the Linux GTK3 + WebKitGTK 4.1 backend.
type engine struct {
	opts           Options
	view           unsafe.Pointer
	token          string             // per-launch capability token (security layer 3)
	allowed        []*regexp.Regexp   // compiled AllowOrigins patterns
	schemeRequests chan unsafe.Pointer // hfd:// scheme requests
	messages       chan scriptMsg     // IPC JS→Go messages
	uiTasks        chan func()        // tasks to run on the GTK main thread
	done           chan struct{}      // closed when the window is closed
	closeOnce      sync.Once
}

// gtkEngine is assigned in run() before the GTK loop starts — a happens-before
// relationship with all callbacks (which only fire once gtk_main is running).
var gtkEngine *engine

func newEngine(opts Options) backend {
	return &engine{
		opts:           opts,
		schemeRequests: make(chan unsafe.Pointer, 32),
		messages:       make(chan scriptMsg, 64),
		uiTasks:        make(chan func(), 256),
		done:           make(chan struct{}),
	}
}

// ── Lifecycle ────────────────────────────────────────────────────────────

// run locks the goroutine to the main OS thread and starts the GTK main loop.
func (e *engine) run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	gtkEngine = e

	titleC := C.CString(e.opts.Title)
	defer C.free(unsafe.Pointer(titleC))

	var devURLC *C.char
	if e.opts.DevURL != "" {
		devURLC = C.CString(e.opts.DevURL)
		defer C.free(unsafe.Pointer(devURLC))
	}

	menuC := C.CString(serializeMenu(e.opts))
	defer C.free(unsafe.Pointer(menuC))

	// Security: compile origin allow-list.
	origins := resolveOrigins(e.opts)
	e.allowed = compileOrigins(origins)
	allowListC := C.CString(strings.Join(origins, "\n"))
	defer C.free(unsafe.Pointer(allowListC))

	// Security: per-launch capability token.
	e.token = newToken()
	runtimeWithCfg := fmt.Sprintf("window.__HFD_CONFIG = { token: %q, csp: %q };", e.token, e.opts.CSP) +
		"\n" + string(runtimeJS)
	runtimeC := C.CString(runtimeWithCfg)
	defer C.free(unsafe.Pointer(runtimeC))

	devtools := 0
	if e.opts.Debug {
		devtools = 1
	}

	frameless := 0
	if e.opts.Frameless {
		frameless = 1
	}

	e.view = unsafe.Pointer(C.hfdBootstrap(
		C.int(e.opts.Width), C.int(e.opts.Height), titleC, C.int(devtools),
		C.int(frameless),
		runtimeC, devURLC, menuC, allowListC,
	))

	go e.schemeLoop()
	go e.messageLoop()

	C.gtk_main()
	return nil
}

func (e *engine) isClosed() bool {
	select {
	case <-e.done:
		return true
	default:
		return false
	}
}

func (e *engine) markClosed() {
	e.closeOnce.Do(func() { close(e.done) })
}

// ── C → Go callbacks ────────────────────────────────────────────────────

//export hfdGoOnScriptMessage
func hfdGoOnScriptMessage(payload *C.char, uri *C.char, jscCtx unsafe.Pointer, reply unsafe.Pointer) {
	pageURI := ""
	if uri != nil {
		pageURI = C.GoString(uri)
	}
	gtkEngine.messages <- scriptMsg{
		payload: C.GoString(payload),
		pageURI: pageURI,
		jscCtx:  jscCtx,
		reply:   reply,
	}
	C.g_free(C.gpointer(unsafe.Pointer(payload)))
	C.g_free(C.gpointer(unsafe.Pointer(uri)))
}

//export hfdGoOnSchemeRequest
func hfdGoOnSchemeRequest(request unsafe.Pointer) {
	gtkEngine.schemeRequests <- request
}

//export hfdGoOnPump
func hfdGoOnPump() {
	gtkEngine.drainUI()
}

//export hfdGoOnWindowClosed
func hfdGoOnWindowClosed() {
	gtkEngine.markClosed()
}

//export hfdGoOnMenu
func hfdGoOnMenu(action *C.char) {
	a := C.GoString(action)
	if curBackend == nil {
		return
	}
	go func() { _ = curBackend.emit("menu", map[string]any{"action": a}) }()
}

// ── IPC dispatch ─────────────────────────────────────────────────────────

func (e *engine) messageLoop() {
	for m := range e.messages {
		if e.isClosed() {
			C.hfdReleaseScriptReply(m.reply, m.jscCtx)
			continue
		}

		// Security layer 2: page URI must match AllowOrigins.
		if !uriAllowed(m.pageURI, e.allowed) {
			if e.opts.Debug {
				fmt.Fprintf(os.Stderr, "hfd [debug]: BLOCKED IPC from origin %q\n", m.pageURI)
			}
			e.replyErr(m, fmt.Sprintf("hfd: origin %q is not allowed to call IPC", m.pageURI))
			continue
		}

		var req ipcRequest
		if err := json.Unmarshal([]byte(m.payload), &req); err != nil {
			e.replyErr(m, fmt.Sprintf("hfd: malformed IPC payload: %v", err))
			continue
		}

		// Security layer 3: capability token (constant-time compare).
		if subtle.ConstantTimeCompare([]byte(req.Token), []byte(e.token)) != 1 {
			if e.opts.Debug {
				fmt.Fprintf(os.Stderr, "hfd [debug]: REJECTED IPC (bad token) handler %q\n", req.Name)
			}
			e.replyErr(m, "hfd: invalid token — bridge failed authentication")
			continue
		}

		if req.Name == "" {
			e.replyErr(m, "hfd: missing handler name")
			continue
		}

		h, ok := lookupHandler(req.Name)
		if !ok {
			e.replyErr(m, fmt.Sprintf("hfd: handler %q not yet Bound", req.Name))
			continue
		}

		if e.opts.Debug {
			fmt.Fprintf(os.Stderr, "hfd [debug]: call handler %s\n", req.Name)
		}

		// Run the handler off the main thread.
		go func(m scriptMsg, h Handler, args string) {
			defer func() {
				if r := recover(); r != nil {
					e.replyErr(m, fmt.Sprintf("hfd: handler panic: %v", r))
				}
			}()
			result, err := h(args)
			if err != nil {
				e.replyErr(m, err.Error())
				return
			}
			data, jerr := json.Marshal(result)
			if jerr != nil {
				e.replyErr(m, fmt.Sprintf("hfd: marshal result: %v", jerr))
				return
			}
			e.reply(m, data)
		}(m, h, argsOrNull(req.Args))
	}
}

// ── IPC reply helpers ────────────────────────────────────────────────────

func (e *engine) reply(m scriptMsg, data []byte) {
	if e.isClosed() {
		C.hfdReleaseScriptReply(m.reply, m.jscCtx)
		return
	}
	e.uiTasks <- func() {
		jsonC := C.CString(string(data))
		C.hfdReplyJSON(m.reply, m.jscCtx, jsonC)
		C.free(unsafe.Pointer(jsonC))
	}
}

func (e *engine) replyErr(m scriptMsg, msg string) {
	if e.isClosed() {
		C.hfdReleaseScriptReply(m.reply, m.jscCtx)
		return
	}
	e.uiTasks <- func() {
		msgC := C.CString(msg)
		C.hfdReplyError(m.reply, m.jscCtx, msgC)
		C.free(unsafe.Pointer(msgC))
	}
}

// ── Go → JS: emit ───────────────────────────────────────────────────────

func (e *engine) emit(name string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("hfd: marshal event %q: %w", name, err)
	}
	if e.isClosed() {
		return nil
	}
	script := fmt.Sprintf("window.hfd._emit(%q, %s)", name, string(data))
	e.uiTasks <- func() {
		scriptC := C.CString(script)
		C.hfdEvaluate(e.view, scriptC, C.gssize(len(script)))
		C.free(unsafe.Pointer(scriptC))
	}
	return nil
}

// ── hfd:// scheme serving ────────────────────────────────────────────────

func (e *engine) schemeLoop() {
	for req := range e.schemeRequests {
		if e.isClosed() {
			continue
		}
		e.serveScheme(req)
	}
}

func (e *engine) serveScheme(req unsafe.Pointer) {
	uriC := C.hfdRequestGetURI(req)
	uri := C.GoString(uriC)

	u, err := url.Parse(uri)
	if err != nil {
		e.finishText(req, "hfd:// 400 bad uri")
		return
	}

	name, ok := resolveAssetPath(u.Path)
	if !ok {
		e.finishText(req, "hfd:// 403")
		return
	}

	if name == "__runtime/hfd.js" {
		e.finish(req, runtimeJS, "text/javascript; charset=utf-8")
		return
	}

	var data []byte
	if e.opts.Assets != nil {
		data, err = readAsset(e.opts.Assets, name)
		if err != nil {
			e.finishText(req, fmt.Sprintf("hfd:// 404: %s", name))
			return
		}
	} else if name == "index.html" {
		data = []byte(defaultIndexHTML)
	} else {
		e.finishText(req, fmt.Sprintf("hfd:// 404: Assets not configured, %s not found", name))
		return
	}

	e.finish(req, data, mimeFor(name))
}

func (e *engine) finish(req unsafe.Pointer, data []byte, mime string) {
	e.uiTasks <- func() {
		dataC := C.CBytes(data)
		mimeC := C.CString(mime)
		C.hfdFinishRequest(req, dataC, C.gssize(len(data)), mimeC)
		C.free(unsafe.Pointer(dataC))
		C.free(unsafe.Pointer(mimeC))
	}
}

func (e *engine) finishText(req unsafe.Pointer, text string) {
	e.finish(req, []byte(text), "text/plain; charset=utf-8")
}

// ── UI thread pump ───────────────────────────────────────────────────────

func (e *engine) drainUI() {
	for {
		select {
		case f := <-e.uiTasks:
			if e.isClosed() {
				return
			}
			f()
		default:
			return
		}
	}
}

// ── onMain: run a closure on the GTK main thread and wait ────────────────

func onMain[T any](e *engine, run func() T) (T, error) {
	var zero T
	if e.isClosed() {
		return zero, fmt.Errorf("hfd: app has closed")
	}
	ch := make(chan T, 1)
	e.uiTasks <- func() { ch <- run() }
	select {
	case v := <-ch:
		return v, nil
	case <-e.done:
		return zero, fmt.Errorf("hfd: app closed while waiting for the UI")
	}
}

// ── Native API: clipboard ────────────────────────────────────────────────

func (e *engine) setClipboard(text string) error {
	_, err := onMain(e, func() struct{} {
		cs := C.CString(text)
		C.hfdClipboardSet(cs)
		C.free(unsafe.Pointer(cs))
		return struct{}{}
	})
	return err
}

func (e *engine) getClipboard() (string, error) {
	str, err := onMain(e, func() *C.char {
		return C.hfdClipboardGet()
	})
	if err != nil {
		return "", err
	}
	if str == nil {
		return "", nil
	}
	defer C.g_free(C.gpointer(unsafe.Pointer(str)))
	return C.GoString(str), nil
}

// ── Native API: dialogs ──────────────────────────────────────────────────

func (e *engine) openFileDialog(title, serializedFilters, startDir string) (string, bool, error) {
	path, err := onMain(e, func() *C.char {
		t := C.CString(title)
		defer C.free(unsafe.Pointer(t))
		f := C.CString(serializedFilters)
		defer C.free(unsafe.Pointer(f))
		d := C.CString(startDir)
		defer C.free(unsafe.Pointer(d))
		return C.hfdDialogOpenFile(t, f, d)
	})
	if err != nil {
		return "", false, err
	}
	if path == nil {
		return "", false, nil
	}
	defer C.g_free(C.gpointer(unsafe.Pointer(path)))
	return C.GoString(path), true, nil
}

func (e *engine) openFolderDialog(title, startDir string) (string, bool, error) {
	path, err := onMain(e, func() *C.char {
		t := C.CString(title)
		defer C.free(unsafe.Pointer(t))
		d := C.CString(startDir)
		defer C.free(unsafe.Pointer(d))
		return C.hfdDialogOpenFolder(t, d)
	})
	if err != nil {
		return "", false, err
	}
	if path == nil {
		return "", false, nil
	}
	defer C.g_free(C.gpointer(unsafe.Pointer(path)))
	return C.GoString(path), true, nil
}

func (e *engine) saveFileDialog(title, suggestedName string) (string, bool, error) {
	path, err := onMain(e, func() *C.char {
		t := C.CString(title)
		defer C.free(unsafe.Pointer(t))
		n := C.CString(suggestedName)
		defer C.free(unsafe.Pointer(n))
		return C.hfdDialogSaveFile(t, n)
	})
	if err != nil {
		return "", false, err
	}
	if path == nil {
		return "", false, nil
	}
	defer C.g_free(C.gpointer(unsafe.Pointer(path)))
	return C.GoString(path), true, nil
}

func (e *engine) showMessage(title, message string, level int) (bool, error) {
	ok, err := onMain(e, func() C.int {
		t := C.CString(title)
		defer C.free(unsafe.Pointer(t))
		m := C.CString(message)
		defer C.free(unsafe.Pointer(m))
		return C.hfdDialogMessage(t, m, C.int(level))
	})
	return ok == 1, err
}

// ── Native API: window ───────────────────────────────────────────────────

func (e *engine) setTitle(title string) error {
	_, err := onMain(e, func() struct{} {
		t := C.CString(title)
		C.hfdSetTitle(t)
		C.free(unsafe.Pointer(t))
		return struct{}{}
	})
	return err
}

func (e *engine) closeWindow() error {
	_, err := onMain(e, func() struct{} {
		C.hfdCloseWindow()
		return struct{}{}
	})
	return err
}

func (e *engine) minimizeWindow() error {
	_, err := onMain(e, func() struct{} {
		C.hfdWindowMinimize()
		return struct{}{}
	})
	return err
}

func (e *engine) maximizeWindow() error {
	_, err := onMain(e, func() struct{} {
		C.hfdWindowMaximize()
		return struct{}{}
	})
	return err
}

func (e *engine) unmaximizeWindow() error {
	_, err := onMain(e, func() struct{} {
		C.hfdWindowUnmaximize()
		return struct{}{}
	})
	return err
}

func (e *engine) toggleMaximize() (bool, error) {
	res, err := onMain(e, func() C.int {
		return C.hfdWindowToggleMaximize()
	})
	return res == 1, err
}

func (e *engine) isMaximized() (bool, error) {
	res, err := onMain(e, func() C.int {
		return C.hfdWindowIsMaximized()
	})
	return res == 1, err
}

func (e *engine) startDrag() error {
	_, err := onMain(e, func() struct{} {
		C.hfdWindowStartDrag()
		return struct{}{}
	})
	return err
}
