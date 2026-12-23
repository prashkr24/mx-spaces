MX Spaces and Mouse Studio for Windows 10/11
Logitech MX Master 3S over Bluetooth (046D B034)

Extract the entire ZIP first. Keep MX.html beside the apps.
Use MX Spaces-amd64.exe for Intel and AMD x64 PCs.
Use MX Spaces-arm64.exe for Windows on ARM, including Snapdragon PCs.

The executables are unsigned. Run them only if permitted on this computer.
No administrator access, setup program, account or external service is needed.
No login item is created. The source and tests are in Source.
The builds were cross-compiled on macOS. Live Windows HID access is unverified.

Button shortcuts
1. Pair the mouse in Windows. Create a second desktop with Win + Ctrl + D if needed.
2. Close other mouse tools and the Mouse Studio tab.
3. Choose Check connection. This only reads the three button states.
4. Click Start. Keep the app open or minimized.
   Rear button     Previous virtual desktop    Win + Ctrl + Left
   Front button    Next virtual desktop        Win + Ctrl + Right
   Thumb rest      Show or restore desktop     Win + D
   Thumb wheel     Native horizontal scrolling in supported apps
5. Click Stop before changing hosts or using Mouse Studio. Closing the window
   also attempts to release the buttons. If the mouse disconnects or the
   helper exits unexpectedly, power-cycle it and start again.

Mouse Studio
Click Open Mouse Studio while stopped. Keep the window open to serve MX.html
at http://127.0.0.1:38731/ on this PC. Choose Connect mouse in Chrome or Edge
and grant access to the MX Master 3S. You can also use Open-Mouse-Studio.cmd
or open MX.html directly in Chrome or Edge. Local file storage and permission
persistence vary. Use the same browser profile and address each time.

Release the slider to try a DPI. Use Check mouse DPI to query the sensor.
Save & apply DPI remembers only that value. Each other setting has a separate
save button. Save & apply all commits all available controls. The button menus
control ordinary native mouse assignments when MX Spaces is stopped. Leave
them at their defaults if you only want shortcuts while the helper is running.
Use Export and Import to move a profile between computers.

If Check connection cannot find the device, wake it and check that Windows
exposes the Logitech vendor collection. This helper targets direct Bluetooth,
not a receiver. If business device policies block HID access or shortcuts,
contact your administrator. Avoid running multiple mouse tools concurrently.

Rebuilding is optional. Source/Build.cmd uses a Windows Go compiler (1.23+)
and the standard library. No third-party Go modules are required.
