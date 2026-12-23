// MX Spaces · Apple frameworks only. No network, file storage or login item.
// Build on this Mac from the outputs folder:
// xcrun swiftc -target arm64-apple-macosx13.0 -O MXSpaces.swift -o "MX Spaces.app/Contents/MacOS/MXSpaces"
// codesign --force --sign - "MX Spaces.app"
import Cocoa
import IOKit.hid
import Carbon.HIToolbox

let ids: [UInt8] = [0x53, 0x56, 0xc3]
let names = ["Previous Space", "Next Space", "Mission Control"]
struct Problem: Error { let message: String; init(_ m: String){ message=m } }
func require(_ b: Bool,_ message: String) throws { if !b { throw Problem(message) } }

struct Buttons {
    var down = Set<UInt8>()
    mutating func presses(_ data: [UInt8]) -> [Int] {
        var next = Set<UInt8>()
        for i in stride(from: 0, to: min(8,data.count-1), by: 2) {
            if data[i] == 0 && ids.contains(data[i+1]) { next.insert(data[i+1]) }
        }
        defer { down = next }
        return ids.indices.filter { next.contains(ids[$0]) && !down.contains(ids[$0]) }
    }
}
func key(_ n: Int) -> (CGKeyCode,CGEventFlags) {
    let codes = [kVK_LeftArrow,kVK_RightArrow,kVK_UpArrow]
    return (CGKeyCode(codes[n]),[.maskControl,.maskNumericPad,.maskSecondaryFn])
}
func sendShortcut(_ n: Int) {
    let (code,flags)=key(n)
    guard let source=CGEventSource(stateID:.privateState),
          let press=CGEvent(keyboardEventSource:source,virtualKey:code,keyDown:true),
          let release=CGEvent(keyboardEventSource:source,virtualKey:code,keyDown:false) else {return}
    press.flags=flags; release.flags=flags
    press.post(tap:.cghidEventTap); release.post(tap:.cghidEventTap)
}
func frame(_ index:UInt8,_ tag:UInt8,_ args:[UInt8])->[UInt8] {
    [0x11,0xff,index,tag]+args+Array(repeating:0,count:16-args.count)
}
func payload(_ raw:[UInt8])->[UInt8]? {
    let b=raw.count==20 && raw.first==17 ? Array(raw.dropFirst()) : raw
    guard b.count==19 && (b[0]==255 || b[0]==0) else {return nil}
    return b
}
// All replies are received on a dedicated IOKit queue, including during setup.
// Keep each session's buffer alive until IOKit confirms cancellation.
final class Inbox {
    let queue=DispatchQueue(label:"local.mxspaces.hid")
    let buffer=UnsafeMutablePointer<UInt8>.allocate(capacity:64)
    deinit { buffer.deallocate() }
    var pending:(UInt8,UInt8)?
    var done:DispatchSemaphore?
    var reply:Result<[UInt8],Problem>?
    var removed=false
    var reports=0
    weak var owner:Mouse?
    func receive(_ raw:[UInt8]){
        guard let b=payload(raw) else{return}
        reports += 1
        if b[2]==0 {
            DispatchQueue.main.async { [weak self] in
                guard let self,let m=self.owner,m.inbox===self,m.active,m.index==b[1] else{return}
                for n in m.buttons.presses(Array(b.dropFirst(3))) {m.action(n)}
            }
            return
        }
        guard let (i,t)=pending,reply==nil else{return}
        if b[1]==i && b[2]==t {reply = .success(Array(b.dropFirst(3)))}
        else if (b[1]==255 || b[1]==143) && b[2]==i && b[3]==t {reply = .failure(Problem("HID++ error \(b[4])."))}
        else {return}
        done?.signal()
    }
}
final class Mouse {
    var device:IOHIDDevice?
    var manager:IOHIDManager?
    var inbox=Inbox()
    var index:UInt8=0, sw:UInt8=6
    var buttons=Buttons()
    var owned=[UInt8]()
    var active=false
    var action: (Int)->Void = { _ in }
    var lost: ()->Void = {}
    func request(_ i:UInt8,_ function:UInt8,_ args:[UInt8]) throws -> [UInt8] {
        let box=inbox
        guard let d=device,!box.queue.sync(execute:{box.removed}) else {throw Problem("Mouse disconnected.")}
        sw=sw%15+1
        let tag=function<<4|sw, packet=frame(i,tag,args)
        let signal=DispatchSemaphore(value:0)
        box.queue.sync {box.pending=(i,tag); box.reply=nil; box.done=signal}
        defer {box.queue.sync {box.pending=nil;box.done=nil}}
        let result=packet.withUnsafeBufferPointer {IOHIDDeviceSetReport(d,kIOHIDReportTypeOutput,17,$0.baseAddress!,packet.count)}
        try require(result==kIOReturnSuccess,"HID++ send failed (\(result)). Check Input Monitoring and reopen the app.")
        _=signal.wait(timeout:.now()+1.6)
        let (reply,removed,count)=box.queue.sync {(box.reply,box.removed,box.reports)}
        try require(!removed,"Mouse disconnected.")
        guard let reply else {throw Problem("No reply for feature index \(i), function \(function). Received \(count) vendor reports. Wake mouse and check Input Monitoring.")}
        return try reply.get()
    }
    func flags(_ id:UInt8)throws ->UInt8 {
        let b=try request(index,2,[0,id])
        try require(b[0]==0 && b[1]==id,"Unexpected button ID.")
        return b[2]
    }
    func set(_ id:UInt8,_ on:Bool)throws {
        // Only change temporary diversion. Zero remap means no assignment change.
        _=try request(index,3,[0,id,on ? 3:2,0,0])
        let value=try flags(id)
        try require((value & 1 != 0)==on,"The mouse did not confirm the button change.")
    }
    func start(probe:Bool=false) throws {
        let m=IOHIDManagerCreate(kCFAllocatorDefault,IOOptionBits(0x8)) // kIOHIDManagerOptionIndependentDevices
        manager=m
        IOHIDManagerSetDeviceMatching(m,["VendorID":0x046d,"ProductID":0xb034] as CFDictionary)
        guard let devices=IOHIDManagerCopyDevices(m) as? Set<IOHIDDevice>,devices.count==1,let d=devices.first else {
            throw Problem("Connect one MX Master 3S (Bluetooth B034), wake it, then retry.")
        }
        try require(IOHIDDeviceOpen(d,0)==kIOReturnSuccess,"Mouse access denied. Check Input Monitoring, then reopen MX Spaces.")
        device=d; buttons=Buttons()
        let box=Inbox()
        inbox=box; box.owner=self
        let ctx=Unmanaged.passUnretained(box).toOpaque()
        IOHIDDeviceRegisterInputReportCallback(d,box.buffer,64,{context,result,_,type,id,bytes,length in
            guard let context,result==0,type==kIOHIDReportTypeInput,
                  (id==17 || (length==20 && bytes[0]==17)),length==19 || length==20 else {return}
            Unmanaged<Inbox>.fromOpaque(context).takeUnretainedValue().receive(Array(UnsafeBufferPointer(start:bytes,count:length)))
        },ctx)
        IOHIDDeviceRegisterRemovalCallback(d,{context,_,_ in
            guard let context else {return}
            let b=Unmanaged<Inbox>.fromOpaque(context).takeUnretainedValue()
            b.removed=true; b.done?.signal()
            DispatchQueue.main.async {if let m=b.owner,m.inbox===b,m.active {m.lost()}}
        },ctx)
        IOHIDDeviceSetDispatchQueue(d,box.queue)
        IOHIDDeviceSetCancelHandler(d){ [d,box] in withExtendedLifetime((d,box)){} }
        IOHIDDeviceActivate(d)
        do {index=try request(0,0,[0x1b,0x04])[0]}
        catch {index=try request(0,0,[0x1b,0x04])[0]}
        try require(index>0,"Controls V4 is unavailable.")
        for id in ids {
            let current=try flags(id)
            try require(current & 0x55 == 0,"Another tool has diverted a button. Quit it and power-cycle the mouse first.")
        }
        if probe {return}
        for id in ids {owned.append(id);try set(id,true)}
        active=true
    }
    func stop() -> Bool {
        active=false
        var clean=true
        if let d=device {
            for id in owned.reversed() {
                do {try set(id,false)} catch {clean=false}
            }
            IOHIDDeviceCancel(d)
            IOHIDDeviceClose(d,0)
        }
        owned=[];device=nil;manager=nil;index=0
        return clean
    }
}

final class Panel:NSObject,NSApplicationDelegate,NSWindowDelegate {
    let mouse=Mouse()
    let window=NSWindow(contentRect:NSRect(x:0,y:0,width:490,height:392),styleMask:[.titled,.closable,.miniaturizable],backing:.buffered,defer:false)
    let status=NSTextField(wrappingLabelWithString:"")
    let toggle=NSButton(title:"Start",target:nil,action:nil)
    func label(_ text:String,_ y:Int,_ size:CGFloat=14,_ bold:Bool=false) {
        let item=NSTextField(labelWithString:text)
        item.font = .systemFont(ofSize:size,weight:bold ? .semibold:.regular)
        item.frame=NSRect(x:24,y:y,width:445,height:28)
        window.contentView?.addSubview(item)
    }
    func applicationDidFinishLaunching(_ notification:Notification){
        window.title="MX Spaces 1.2";window.delegate=self;window.isReleasedWhenClosed=false
        label("MX Master 3S  ·  Bluetooth",335,21,true)
        label("Rear button     →    Previous Space     ⌃ ←",291)
        label("Front button    →    Next Space            ⌃ →",261)
        label("Thumb rest      →    Mission Control      ⌃ ↑",231)
        label("Thumb wheel keeps its native horizontal scrolling.",192,13)
        label("Keep the app open or minimized. Quit to release buttons.",169,13)
        status.frame=NSRect(x:24,y:64,width:442,height:90)
        status.font = .systemFont(ofSize:13);status.textColor = .secondaryLabelColor
        status.stringValue="Stopped. Start may ask for permission to send shortcuts and monitor mouse input."
        window.contentView?.addSubview(status)
        toggle.target=self;toggle.action = #selector(change)
        toggle.frame=NSRect(x:18,y:17,width:151,height:36)
        window.contentView?.addSubview(toggle)
        let checkButton=NSButton(title:"Check connection",target:self,action:#selector(probe))
        checkButton.frame=NSRect(x:170,y:17,width:190,height:36)
        window.contentView?.addSubview(checkButton)
        let quit=NSButton(title:"Quit",target:self,action:#selector(exitApp))
        quit.frame=NSRect(x:365,y:17,width:107,height:36)
        window.contentView?.addSubview(quit)
        mouse.action={ [weak self] n in
            guard let self else {return}
            guard CGPreflightPostEventAccess() else {self.stop("Shortcut permission lost.");return}
            sendShortcut(n);self.status.stringValue="Running  ·  Last shortcut sent — "+names[n]
        }
        mouse.lost={ [weak self] in self?.stop("Disconnected. Reconnect and click Start.") }
        window.center();window.makeKeyAndOrderFront(nil);NSApp.activate(ignoringOtherApps:true)
    }
    func stop(_ text:String) {
        let ok=mouse.stop()
        toggle.title="Start"
        status.stringValue=text+(ok ? "" : " Button release unconfirmed. Switch the mouse off and on to reset temporary diversion.")
    }
    @objc func probe(){
        if mouse.active {status.stringValue="Running. Stop before testing the connection.";return}
        guard CGPreflightListenEventAccess() else {
            status.stringValue="Input Monitoring unavailable. Check permission for this build and reopen the app.";return
        }
        do {
            try mouse.start(probe:true)
            stop("Bluetooth verified. All three buttons responded. Click Start to enable shortcuts.")
        }catch{stop((error as? Problem)?.message ?? error.localizedDescription)}
    }
    @objc func change(){
        if mouse.active {stop("Stopped. Original button handling restored if connected.");return}
        guard CGPreflightPostEventAccess() || CGRequestPostEventAccess() else {
            status.stringValue="Allow MX Spaces under Privacy & Security → Device Control and Data Access (Accessibility on earlier macOS). Reopen the app and press Start.";return
        }
        guard CGPreflightListenEventAccess() || CGRequestListenEventAccess() else {
            status.stringValue="Allow MX Spaces under Privacy & Security → Input Monitoring if permitted. Quit, reopen and press Start.";return
        }
        do {
            try mouse.start()
            toggle.title="Stop";status.stringValue="Running. If the mouse sleeps and buttons stop responding, click Stop and Start again."
        } catch {stop((error as? Problem)?.message ?? error.localizedDescription)}
    }
    @objc func exitApp(){NSApp.terminate(nil)}
    func applicationShouldTerminateAfterLastWindowClosed(_ sender:NSApplication)->Bool { true }
    func applicationWillTerminate(_ notification:Notification){_ = mouse.stop()}
}
if CommandLine.arguments.contains("--self-test") {
    var b=Buttons()
    for i in ids.indices {
        let event=frame(9,0,[0,ids[i]])
        precondition(payload(event)==payload(Array(event.dropFirst())))
        precondition(b.presses(Array(event.dropFirst(4))) == [i])
        precondition(b.presses([0,ids[i]]).isEmpty)
        precondition(b.presses([0,0]).isEmpty)
    }
    precondition(b.presses([0,82,0,196]).isEmpty)
    precondition(b.presses([0,83,0,86]) == [0,1])
    precondition(b.presses([0,86,0,195]) == [2])
    precondition(key(0).0==123 && key(1).0==124 && key(2).0==126)
    precondition(ids[2]==0xc3 && key(2).1.contains(.maskControl))
    precondition(frame(9,0x37,[0,83,3,0,0]).count==20)
    let box=Inbox()
    box.pending=(9,0x27);box.done=DispatchSemaphore(value:0)
    box.queue.async {
        box.receive(frame(9,0x28,[0,83,0]))
        box.receive(frame(9,0x27,[0,83,0]))
    }
    precondition(box.done!.wait(timeout:.now()+1) == .success)
    let verified=box.queue.sync {try? box.reply?.get()}
    precondition(verified?[1]==83)
    print("PASS: async reply matching,  Bluetooth framing, button IDs, edge detection, simultaneous presses, shortcut key codes")
} else {
    let app=NSApplication.shared
    let panel=Panel()
    app.setActivationPolicy(.regular);app.delegate=panel;app.run()
}
