Zed (or any Agent Client Protocol editor) driving desk's cards: the agent panel lists cards as threads, a session's header opens the card in Zed.

1. Ask: "Zed" / "Another ACP editor" / "Not now".

2. Zed: `config_set("ide.zed", true)`. desk then adds itself to Zed's agents in Zed's settings.json (a toast says so, or why not). Tell them to open Zed's agent panel and pick desk; desk must be running.
   Docs: sessions/editors#setting-up-zed

3. Another editor: turn the same switch on (`config_set("ide.zed", true)`: it lets every ACP editor in), then their editor runs `desk acp`; Settings → IDE shows the command with Copy.
   Docs: sessions/editors#other-acp-clients

4. Check: `setup_status` shows the IDE switch on.
