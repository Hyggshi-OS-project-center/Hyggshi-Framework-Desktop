/**
 * Hyggshi Framework Desktop — JS runtime (embedded into the webview, no npm)
 *
 * Mechanics:
 * - hfd.call(name, args) → postMessage JSON qua script message handler "hfd"
 *   (register_script_message_handler_with_reply) → WebKit delivers a REAL Promise;
 *   Go completes the handler and replies via WebKitScriptMessageReply.
 * - hfd.on(name, cb) → register listener; Go fires events via evaluate_javascript("_emit").
 */
(() => {
	"use strict";

	if (window.hfd) return; // idempotent — never inject twice

	// Go wraps this file in a closure that defines __HFD_CONFIG.
	const cfg = typeof __HFD_CONFIG === "undefined" ? { token: "" } : __HFD_CONFIG;

	// WebKit's allow list ignores ports, so check the exact origin here.
	if (cfg.allow && !cfg.allow.some((re) => new RegExp(re).test(location.href))) return;

	// Captured before any page script runs, so replacing these later cannot
	// intercept the token.
	const handler = window.webkit.messageHandlers.hfd;
	const post = handler.postMessage.bind(handler);
	const stringify = JSON.stringify;
	const token = stringify(cfg.token);

	console.log("[hfd] runtime injected via user script");
	const listeners = new Map();

	window.hfd = {
		/**
		 * Call a Bind'ed Go handler. Returns a Promise (WebKit native reply).
		 * @param {string} name  handler name
		 * @param {any}    args  payload (JSON-serializable)
		 */
		call(name, args) {
			// Joined as strings: no object holding the token ever reaches
			// stringify, where a page's toJSON hook could see it.
			return post(
				'{"type":"call","name":' + stringify(name) +
				',"args":' + (stringify(args) ?? "null") +
				',"token":' + token + "}"
			);
		},

		/**
		 * Register a listener for a Go → JS event.
		 * @param {string}   name
		 * @param {Function} cb
		 * @returns {Function} unsubscribe function
		 */
		on(name, cb) {
			if (!listeners.has(name)) listeners.set(name, []);
			listeners.get(name).push(cb);
			return () => this.off(name, cb);
		},

		off(name, cb) {
			const list = listeners.get(name) || [];
			const i = list.indexOf(cb);
			if (i >= 0) list.splice(i, 1);
		},

		/** Internal: Go fires events here (via evaluate_javascript) */
		_emit(name, data) {
			for (const cb of [...(listeners.get(name) || [])]) {
				try { cb(data); } catch (e) {
					console.error(`hfd: listener "${name}" error`, e);
				}
			}
		},
	};
})();
