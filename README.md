# MX Spaces and Mouse Studio for the Logitech MX Master 3S

Extract the whole ZIP first. Open the **macOS** or **Windows** folder and keep its files together. You only need the folder for the computer you are using.

## Choose what you want to do

| Goal | What to open | What needs to stay running |
| --- | --- | --- |
| Change DPI, wheel settings or native button actions | Mouse Studio in desktop Chrome or Edge | The tab can close after verification. Open it again to restore settings after a reset. |
| Switch desktops and open Mission Control on Mac | MX Spaces.app v1.2 | Keep MX Spaces running, minimized if you like. |
| Switch virtual desktops and show the desktop on Windows | MX Spaces for your Windows processor | Keep the helper running. |
| Use the thumb wheel for horizontal scrolling | An app with horizontally scrollable content | Neither helper is required for native horizontal scrolling. |

**Recommended order:** Pair the mouse, configure it in Mouse Studio, close the browser tab, then start MX Spaces. Before changing settings later, click **Stop** in MX Spaces. Quit competing mouse utilities such as Options+ or LinearMouse while testing.

On a managed computer, check that local apps, browser HID access and the required permissions are allowed. If you only want browser configuration, you can skip the native app entirely.

## Button layout

The rear and front buttons are the two small buttons beside the thumb wheel. Press down on the thumb rest for the third action. A single press triggers it. No swipe or drag is required.

| Physical control | macOS v1.2 | Windows |
| --- | --- | --- |
| Rear, button 4 | Previous Space, Control + Left | Previous desktop, Win + Ctrl + Left |
| Front, button 5 | Next Space, Control + Right | Next desktop, Win + Ctrl + Right |
| Thumb rest | **Mission Control**, Control + Up | **Show or restore desktop**, Win + D |
| Side wheel | Native horizontal scroll | Native horizontal scroll |

On Mac, the thumb press opens the overview you get by swiping up with three fingers. Version 1.1 used F11 for Show Desktop. If you still see F11, quit that copy and open the bundled v1.2 app. The Windows build retains Win + D.

The helper temporarily takes over these three buttons. Mouse Studio's button menus set the normal actions used when the helper is stopped. Choosing **Gesture button** in a browser dropdown does not assign Mission Control.

## Mac setup

The supplied Mac executable targets Apple silicon and macOS 13 or later. The native helper looks for a directly paired Bluetooth MX Master 3S with vendor ID 046D and product ID B034. A Bolt receiver is outside the native helper's scope.

1. Pair the 3S in System Settings → Bluetooth. Confirm the pointer moves. Create at least two desktops in Mission Control for testing.
2. Keep one copy of **MX Spaces.app** in a stable location. Quit older copies. Open the bundled app and confirm the title reads **MX Spaces 1.2**.
3. Click **Check connection** to read the three button states. If necessary, open System Settings → Privacy & Security → **Input Monitoring**. Enable the current app if permitted. Use **+** to select it if missing.
4. Click **Start**. To allow keyboard shortcuts, use Privacy & Security → **Device Control and Data Access** on macOS 27, or **Accessibility** on earlier versions. If the system shows a separate Events permission, that is the one for posting shortcuts.
5. After changing permissions, quit and reopen the app. Check connection again, then click **Start**. Wait for **Running**.
6. Press the thumb rest. The window should report Mission Control as the last shortcut sent. Test both side buttons from a desktop with a neighbor in the relevant direction.
7. Click **Stop** to release the buttons. Quit before changing versions or switching computers.

The two permissions serve different purposes. Input Monitoring lets the app read mouse reports. The second permission lets it send shortcuts. A successful connection check alone does not activate button handling. macOS may ask again after an update or a local rebuild. If a stale entry persists, confirm that the entry points to the copy you intend to use.

### Open Mouse Studio on Mac

Double-click **Start-local.command**. This optional launcher needs an existing Python 3 and opens Google Chrome at http://127.0.0.1:38731/. Keep the Terminal window open while using the page. Press Control + C in that window to stop the local server.

Alternatively, open **MX.html** directly in desktop Chrome or Edge. Browser permissions and storage can vary with local files. Choose a consistent location before saving a profile.

## Windows setup

The package includes unsigned, portable 64-bit Windows builds. No Go installation is needed to run them. For the processor type, check Settings → System → About → System type.

| Processor | Executable |
| --- | --- |
| Intel or AMD x64 | MX Spaces-amd64.exe |
| ARM64, including Snapdragon | MX Spaces-arm64.exe |

1. Pair the Bluetooth mouse in Windows. Create a second desktop with Win + Ctrl + D if needed.
2. Run the appropriate executable. Keep **MX.html** beside it.
3. With button handling stopped, click **Open Mouse Studio** for the local browser page. Keep the helper window open while using this address. You can also use **Open-Mouse-Studio.cmd** to open the HTML file directly.
4. When finished configuring the mouse, close the browser tab. Click **Check connection**, then **Start**.
5. Test the buttons using the table above. Keep the app open or minimized. Click **Stop** before opening Mouse Studio again or switching hosts.

If Windows or an administrator blocks execution, follow the device's software approval process. The package includes the source for review.

## Mouse Studio controls

1. Wake the mouse and click **Connect mouse**. Select the MX Master 3S in Chrome or Edge. A browser permission grant applies to that browser profile and address.
2. Wait for the device readings. Expand **Device features & activity** to see the HID++ features and recent errors.
3. Use the save button beside the setting you want. Each individual save writes the setting, checks the response, and updates that part of the local profile. It leaves other pending edits alone.

| Control | What it does |
| --- | --- |
| DPI | Release the slider to try a value immediately. **Check mouse DPI** reads the sensor again. **Save & apply DPI** remembers it. The tested 3S reported 200 to 8000 DPI in steps of 50. |
| Rear, front and thumb rest | Assign compatible native mouse actions. Each button has its own save control. **Reset buttons** and **Swap Back and Forward** stage edits. Save the affected buttons to commit them. |
| Side scroll | Reverses the thumb wheel. Leave it off for the normal native direction. |
| Main wheel | Choose SmartShift, fixed ratchet or free-spin. A lower automatic threshold releases sooner. Mode and threshold share one save button. |
| Vertical scroll | Reverses the main wheel independently of the side wheel. |
| Save & apply all | Stores all available settings and sends them together. Some writes may succeed even if another fails. Read the device again after an error. |
| Read again | Reloads the device state and discards pending edits. The DPI preview may already be active on the mouse. |
| Apply saved profile | Sends the saved browser values again. Use this after a reset or silent wake. |

For desktop shortcuts, leave the native buttons at Back, Forward and Gesture button unless you want different fallback actions. To return to those defaults, stop MX Spaces, click **Reset buttons**, then save each button.

### Profiles and moving to another computer

- The browser stores one local profile per browser profile and origin. A direct file and the localhost URL can have different profiles. This ZIP does not include any personal browser settings or permissions.
- Choose **Export** to back up the JSON profile. On the other computer, open Mouse Studio and choose **Import**. Import replaces the saved profile. Select **Apply saved profile** to send it immediately.
- **Restore on connection** runs on page load or a browser connection event when permission is available. A closed tab cannot react to a wake or host change.
- To check persistence, turn off automatic restoration, apply a recognizable value, close and reopen the page and read the mouse. Repeat separately for sleep, Easy-Switch and power cycling. Turn automatic restoration back on afterward.
- Direct Bluetooth is recommended. The web page can also probe Bolt slots 1–6 and uses the first responding 3S. Avoid connecting several identical mice during automatic restoration.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| Check connection works, but Start asks for permission | Review Device Control and Data Access or Accessibility for the current Mac app. Quit and reopen after approval. |
| Running, but no change of desktop | Try the keyboard shortcut directly. Check that two desktops exist and you are moving toward an available one. On Mac, inspect Keyboard → Keyboard Shortcuts → Mission Control. |
| Thumb press shows the desktop on Mac | Confirm the app title says 1.2, close older copies and test Control + Up. |
| Mouse buttons stop responding after sleep | Wake the mouse. Stop and restart the helper. If temporary diversion remains after an unexpected exit, turn the mouse off and on. |
| No HID++ reply or button already diverted | Stop competing utilities, close the browser tab, wake the mouse and check the Bluetooth connection. Power-cycle it if necessary. |
| HID device picker is empty | Pair in system settings first. Use desktop Chrome or Edge. Verify that device policy permits WebHID and the vendor collection is visible. |
| DPI looks different after changing computers | Compare **Check mouse DPI** with the saved profile. Operating-system pointer speed and acceleration can change the feel independently. |
| Horizontal scrolling seems inactive | Test a wide spreadsheet or a zoomed document with horizontal overflow. Check the side wheel is in native mode. |
| Local server cannot start | Close a previous instance using port 38731, or open MX.html directly. Keep the HTML file beside the launcher. |

## Privacy and removal

The helpers use the operating system's HID and shortcut APIs. The app code has no remote account, telemetry or third-party service. The optional local servers bind to 127.0.0.1 and serve the configurator to the same computer. The web app uses browser storage and communicates with a mouse you authorize. Neither helper installs a driver or adds itself to login items.

To remove the tools, stop and quit the helper, close the tab, stop any local launcher and remove the extracted folder. Revoke browser HID and system permissions if no longer needed. Export any desired profile before clearing browser site data. Removing files alone does not clear browser storage.

## Source and verification

- **macOS/MXSpaces.swift** contains the Bluetooth helper. The app bundle includes its metadata. To rebuild a copy with Xcode Command Line Tools, run the following from the copied macOS folder.

```sh
xcrun swiftc -target arm64-apple-macosx13.0 -O MXSpaces.swift -o "MX Spaces.app/Contents/MacOS/MXSpaces"
codesign --force --sign - "MX Spaces.app"
"MX Spaces.app/Contents/MacOS/MXSpaces" --self-test
```

- **Windows/Source** contains the Go source, tests and Build.cmd. The optional build uses Go 1.23 or newer on Windows. It runs tests and builds both processor variants using the standard library. The Go license is included.
- **MX.html** is the complete web source. Both platform folders contain identical copies so the launchers can run independently.

The web configurator was tested on a Bluetooth 3S in Chrome on Mac, including DPI readback and wheel changes. Mac v1.2 passed its shortcut mapping tests and launched successfully. Live Mission Control activation still needs confirmation after permissions are granted. The Windows builds were cross-compiled and the protocol tests passed. Live Windows Bluetooth and Bolt operation remain unverified.
