import AppKit

struct Entry {
    let id: Int
    let title: String
}

let listing = """
tell application id "com.apple.Safari"
    set rows to {}
    repeat with w in windows
        try
            if (count of tabs of w) > 0 then
                set tabTitle to name of current tab of w
                if tabTitle is missing value then set tabTitle to "Untitled"
                set end of rows to {id of w, tabTitle}
            end if
        end try
    end repeat
    return rows
end tell
"""

func selection(_ id: Int) -> String {
    """
    tell application id "com.apple.Safari"
        set w to window id \(id)
        if not (exists w) then return false
        if miniaturized of w then set miniaturized of w to false
        set index of w to 1
        activate
        return true
    end tell
    """
}

func runScript(_ source: String) throws -> NSAppleEventDescriptor {
    var error: NSDictionary?
    let result = NSAppleScript(source: source)!.executeAndReturnError(&error)
    if let error = error {
        throw NSError(domain: "Safari", code: error[NSAppleScript.errorNumber] as? Int ?? -1)
    }
    return result
}

func entries(_ list: NSAppleEventDescriptor) -> [Entry] {
    (0..<list.numberOfItems).compactMap { index in
        guard let pair = list.atIndex(index + 1),
              let id = pair.atIndex(1)?.stringValue.flatMap(Int.init),
              let title = pair.atIndex(2)?.stringValue else { return nil }
        return Entry(id: id, title: title.isEmpty ? "Untitled" : title)
    }
}

final class Panel: NSPanel {
    override var canBecomeKey: Bool { true }
}

final class Switcher: NSObject, NSWindowDelegate {
    let panel = Panel(contentRect: .zero, styleMask: [.borderless], backing: .buffered, defer: false)
    var rows: [Entry] = []
    var message = "No Safari windows open"
    var page = 0
    var testing = false
    var picked: Int?
    var monitor: Any?

    func start() {
        if !testing && !NSRunningApplication.runningApplications(withBundleIdentifier: "com.apple.Safari").isEmpty {
            do { rows = entries(try runScript(listing)) }
            catch { message = "Allow Safari access in Privacy & Security → Automation." }
        }
        panel.level = .floating
        panel.collectionBehavior = [.moveToActiveSpace, .fullScreenAuxiliary]
        panel.isOpaque = false
        panel.backgroundColor = .clear
        panel.hasShadow = true
        panel.delegate = self
        panel.hidesOnDeactivate = false
        render()
        monitor = NSEvent.addLocalMonitorForEvents(matching: .keyDown) { [weak self] event in
            guard !event.isARepeat else { return nil }
            self?.key(Int(event.keyCode))
            return nil
        }
        NSApp.activate(ignoringOtherApps: true)
        panel.makeKeyAndOrderFront(nil)
    }

    func key(_ code: Int) {
        switch code {
        case 53: dismiss()
        case 123 where page > 0: page -= 1; render()
        case 124 where (page + 1) * 9 < rows.count: page += 1; render()
        default:
            if let index = [18,19,20,21,23,22,26,28,25].firstIndex(of: code) { choose(index) }
        }
    }

    func dismiss() {
        panel.delegate = nil
        panel.orderOut(nil)
        if !testing { NSApp.terminate(nil) }
    }

    func windowDidResignKey(_ notification: Notification) { dismiss() }
    @objc func clicked(_ button: NSButton) { choose(button.tag) }

    func choose(_ index: Int) {
        let offset = page * 9 + index
        guard rows.indices.contains(offset) else { return }
        picked = rows[offset].id
        // Hide before activating Safari so resigning key cannot interrupt the Apple event.
        panel.delegate = nil
        panel.orderOut(nil)
        if !testing {
            if (try? runScript(selection(rows[offset].id)).booleanValue) != true { NSSound.beep() }
            NSApp.terminate(nil)
        }
    }

    func render() {
        let screen = NSScreen.screens.first { $0.frame.contains(NSEvent.mouseLocation) } ?? NSScreen.main!
        let frame = screen.visibleFrame
        let visible = rows.dropFirst(page * 9).prefix(9)
        let width = min(510, frame.width - 32)
        let height = CGFloat(max(1,visible.count) * 44 + 100)
        panel.setFrame(NSRect(x: frame.midX-width/2, y: frame.midY-height/2, width: width, height: height), display: false)
        let view = NSVisualEffectView(frame: NSRect(x:0,y:0,width:width,height:height))
        view.material = .popover
        view.state = .active
        view.wantsLayer = true
        view.layer?.cornerRadius = 18
        view.layer?.masksToBounds = true
        panel.contentView = view
        func label(_ text: String, _ x: CGFloat, _ y: CGFloat, _ w: CGFloat, _ size: CGFloat, _ secondary: Bool = false) {
            let field = NSTextField(labelWithString: text)
            field.frame = NSRect(x:x,y:y,width:w,height:22)
            field.font = .systemFont(ofSize:size,weight:secondary ? .regular : .medium)
            field.textColor = secondary ? .secondaryLabelColor : .labelColor
            field.lineBreakMode = .byTruncatingTail
            field.maximumNumberOfLines = 1
            view.addSubview(field)
        }
        if let url = NSWorkspace.shared.urlForApplication(withBundleIdentifier:"com.apple.Safari") {
            let icon = NSImageView(frame:NSRect(x:18,y:height-44,width:30,height:30))
            icon.image = NSWorkspace.shared.icon(forFile:url.path)
            view.addSubview(icon)
        }
        label("Safari",56,height-42,110,17)
        label("\(rows.count) window" + (rows.count == 1 ? "" : "s"),width-106,height-43,100,13,true)
        if rows.isEmpty { label(message,20,51,width-40,14) }
        for (i,row) in visible.enumerated() {
            let y = height-98-CGFloat(i*44)
            let button = NSButton(title:"",target:self,action:#selector(clicked(_:)))
            button.frame = NSRect(x:12,y:y,width:width-24,height:40)
            button.tag = i
            button.isBordered = false
            button.setAccessibilityLabel("\(i+1)  \(row.title)")
            let badge = NSTextField(labelWithString:String(i+1))
            badge.frame = NSRect(x:22,y:y+9,width:26,height:22)
            badge.alignment = .center
            badge.font = .monospacedDigitSystemFont(ofSize:15,weight:.semibold)
            badge.wantsLayer = true
            badge.layer?.backgroundColor = NSColor.controlAccentColor.withAlphaComponent(0.17).cgColor
            badge.layer?.cornerRadius = 5
            view.addSubview(badge)
            label(row.title,60,y+7,width-86,14)
            view.addSubview(button)
        }
        let help = rows.count > 9 ? "← →   Page \(page+1) of \((rows.count+8)/9)     ·     1–9   Select" : (rows.isEmpty ? "" : "Press a number to select")
        label(help,22,10,width-140,12,true)
        label("Esc   Dismiss",width-105,10,100,12,true)
        panel.invalidateShadow()
    }
}

let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let switcher = Switcher()
if CommandLine.arguments.contains("--test") {
    for source in [listing,selection(1)] {
        var error: NSDictionary?
        precondition(NSAppleScript(source:source)!.compileAndReturnError(&error), String(describing:error))
    }
    switcher.testing = true
    switcher.rows = try entries(runScript("return {{82, \"First\"}, {36, \"Second\"}}"))
    precondition(switcher.rows.count == 2)
    switcher.key(19)
    precondition(switcher.picked == 36)
    switcher.picked = nil
    switcher.key(53)
    precondition(switcher.picked == nil)
    switcher.rows = (1...12).map { Entry(id:$0,title:"Test") }
    switcher.key(124)
    switcher.key(20)
    precondition(switcher.picked == 12)
    print("Safari scripts, selection, dismissal and paging passed")
} else {
    DispatchQueue.main.async {
        if CommandLine.arguments.contains("--smoke-test") {
            switcher.testing = true
            switcher.rows = [Entry(id: 41, title: "Window selection test")]
        }
        switcher.start()
        if switcher.testing {
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.35) {
                precondition(switcher.panel.isKeyWindow)
                for code: UInt16 in [53,18] {
                    if code == 18 { switcher.panel.makeKeyAndOrderFront(nil) }
                    let event = NSEvent.keyEvent(with: .keyDown, location: .zero, modifierFlags: [], timestamp: 0, windowNumber: switcher.panel.windowNumber, context: nil, characters: "", charactersIgnoringModifiers: "", isARepeat: false, keyCode: code)!
                    NSApp.sendEvent(event)
                    precondition(!switcher.panel.isVisible)
                    precondition(switcher.picked == (code == 18 ? 41 : nil))
                }
                print("Panel focus, Escape and number key passed")
                NSApp.terminate(nil)
            }
        }
    }
    app.run()
}
