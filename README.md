# AI Code Review Desktop · ForgeDesk

**Windows startup approval** · Both setup and the installed app request UAC approval. Canceling stops startup. A short-lived elevated process verifies approval and exits. The application keeps the permissions of the process that launched it. Windows may request administrator credentials or skip the prompt if already elevated, depending on policy.

**A local workspace for reviewing AI code edits.** Built by [vbqu](https://github.com/vbqu).

Choose a project, attach a few files and ask a model to explain or change them. ForgeDesk shows the current and proposed text side by side. Apply edits one file at a time and undo them in the same session.

[Download Windows x64 setup](https://github.com/vbqu/ai-code-review-desktop/raw/refs/heads/main/ForgeDeskSetup.zip) · [Releases](https://github.com/vbqu/ai-code-review-desktop/releases) · [Build from source](#build-from-source)

![ForgeDesk workspace with quick actions for explaining, refactoring and testing code](welcome.png)

Use the half-circle in the top bar or search for **Toggle theme** in the command menu to switch between light and dark for the current session.

## Review a change

- **Preview locally** with the eye beside a file. Check a file to attach it. Remove it from the prompt with its × button.
- **Switch views** between aligned columns and a single list of changes. The file header counts added and removed lines. Red minus signs mark removals and green plus signs mark additions. Large comparisons fall back to both complete texts.
- **Find actions** with Ctrl+K or Cmd+K. Search for a command and press Enter. Send prompts with Ctrl+Enter or Cmd+Enter.
- **Work on a smaller screen** with a collapsible file panel and a unified diff by default. Motion follows your system’s reduced motion setting.

![ForgeDesk reviewing a proposed JavaScript change using a demo model](preview.png)

Current setup ZIP SHA-256 `216e4517368bc9f58e7a17f0f69f1c038899f3b7de6d0c4845d080f087cb7ab1`

## Install on Windows

1. Extract **ForgeDeskSetup.zip**. Keep the executable named **ForgeDeskSetup.exe**.
2. Run the installer and confirm the install location. It installs under your user profile and adds a Start menu entry. The build is unsigned. Verify its SHA-256 against the ZIP checksum above or build from source if you prefer.
3. Launch **ForgeDesk** from Start. Keep its console open while you use the browser interface. If the browser does not open, use the local link printed in the console. Keep that session link private.
4. Use the **Quit** power icon to stop the server. Closing the tab alone leaves the process running. Relaunch the app after refreshing or closing the tab.

To update, quit the app and run the new setup. To uninstall, quit and remove the two paths below.

- `%LOCALAPPDATA%\Programs\ForgeDesk`
- `%APPDATA%\Microsoft\Windows\Start Menu\Programs\ForgeDesk.cmd`

## Connect a model

Click **Connect model**, select a provider and click **Load models** or enter a model ID manually. Click **Use model** to select it. You can switch providers between tasks. ForgeDesk does not include model weights.

| Provider | Endpoint | What you need |
| --- | --- | --- |
| Ollama | 127.0.0.1:11434 | A running server with a downloaded chat model |
| LM Studio | 127.0.0.1:1234 | A running local server with a loaded chat model |
| OpenAI API | api.openai.com | An API key and a model supporting Chat Completions. API usage may incur charges. |

Local endpoints are separate programs. Check how your chosen provider handles data. For cloud requests ForgeDesk asks before sending the prompt, selected relative paths and complete file contents. **Never attach secrets.** File filters cannot detect every sensitive value. The key stays in the active page between requests and is passed through the local server for OpenAI requests. ForgeDesk does not intentionally save keys or conversations to disk.

## Try a small edit

Open a folder by pasting its absolute path. Check a source file in the sidebar and choose **Edit**. For example, try “Handle an empty list in this function and preserve the existing return type.”

Read both sides of the comparison. The comparison aligns matching lines, including unchanged lines between edits. A ␍ marks a carriage return in line mode. **Apply edit** replaces that file. **Undo** restores the previous text if the file is unchanged. ForgeDesk checks for intervening edits before replacement. Keep your own Git history and run your usual tests.

- **Ask** sends a standalone question. Earlier messages are visible in the tab but are not attached to subsequent requests.
- **Edit** accepts complete replacements of selected existing files only. A model must follow the JSON format. Invalid responses can be rejected without writing.
- The next successful request replaces pending suggestions. Clearing the conversation removes the visible undo controls. Opening another workspace or quitting ends the undo session.
- The app has no model-controlled terminal, automatic execution, file deletion or background agent.
- Limits per request are eight UTF-8 files, 96 KiB each and 192 KiB total. The folder scan stops above 2,000 supported files or 20,000 entries. Hidden folders, common build folders and symbolic links are excluded. Use a smaller folder if needed.

## Build from source

Use Go 1.25 or newer. The app uses the Go standard library and an embedded HTML interface. No JavaScript package manager is required.

~~~sh
go test ./...
go run .
~~~

From a POSIX shell, run `sh build.sh` to test and cross-compile the Windows installer. On Windows, run the following in PowerShell on x64.

~~~powershell
go test ./...
go build -trimpath -ldflags="-s -w" -o ForgeDeskSetup.exe .
~~~

For the browser smoke test, stop any service using port 11434 first. The fixture binds loopback and returns simulated model responses. The test generates welcome.png and preview.png in the working directory.

~~~sh
python -m pip install playwright
python -m playwright install chromium
python smoke.py
~~~

The screenshots use the test fixture. The Windows build was cross-compiled. The browser test exercises the local server, model discovery, local preview, keyboard commands, a mobile viewport, attachment removal, question, edit, view switching, approval, undo and shutdown on Linux. Native Windows setup and live model responses have not been verified.

[MIT license](LICENSE) · vbqu
