//go:build darwin && cgo

#import <Cocoa/Cocoa.h>
extern void traySelection(int);
extern int trayPercent(void);
extern int trayEnglish(void);
void stageWindow(void *window) {
    NSWindow *stage = (NSWindow *)window;
    stage.collectionBehavior = NSWindowCollectionBehaviorFullScreenPrimary;
    [stage toggleFullScreen:nil];
}

// Share WebKit's NSApplication and keep its existing delegate for all events
// except closing the main window. The projector runs in a separate process.
@interface WOZTray : NSObject <NSWindowDelegate>
@property(nonatomic, retain) NSTimer *timer;
@property(nonatomic, assign) NSWindow *window;
@property(nonatomic, retain) id<NSWindowDelegate> original;
@property(nonatomic, retain) NSStatusItem *item;
@end

@implementation WOZTray
- (BOOL)respondsToSelector:(SEL)selector {
    return [super respondsToSelector:selector] || [self.original respondsToSelector:selector];
}
- (id)forwardingTargetForSelector:(SEL)selector {
    return self.original;
}
- (BOOL)windowShouldClose:(NSWindow *)window {
    [window orderOut:nil];
    return NO;
}
- (void)showWindow:(id)sender {
    [NSApp activateIgnoringOtherApps:YES];
    [self.window deminiaturize:nil];
    [self.window makeKeyAndOrderFront:nil];
}
- (void)selectItem:(NSMenuItem *)item {
    traySelection((int)[item.menu indexOfItem:item]);
    [self showWindow:item];
}
- (void)refresh:(NSTimer *)timer {
    NSMenu *menu = self.item.menu;
    BOOL en = trayEnglish();
    int percent = trayPercent();
    [menu itemAtIndex:0].title = en ? @"Open" : @"Öffnen";
    [menu itemAtIndex:1].title = percent < 0 ? @"Downloads" : [NSString stringWithFormat:@"Downloads · %d%%",percent];
    [menu itemAtIndex:2].title = en ? @"Settings" : @"Einstellungen";
    [menu itemAtIndex:4].title = en ? @"Quit" : @"Beenden";
}
- (void)quit:(id)sender {
    // Let webview.Run return so that Go can stop the controller and transfers.
    [NSApp stop:nil];
}
@end

void *installTray(void *window) {
    WOZTray *tray = [WOZTray new];
    tray.window = (NSWindow *)window;
    tray.original = tray.window.delegate;
    [tray.window setFrameAutosaveName:@"Zockrad"];
    tray.item = [[NSStatusBar systemStatusBar] statusItemWithLength:NSSquareStatusItemLength];
    NSImage *icon = [[NSApp applicationIconImage] copy];
    icon.size = NSMakeSize(18, 18);
    tray.item.button.image = icon;
    [icon release];
    tray.item.button.toolTip = @"Zockrad";
    NSMenu *menu = [[NSMenu alloc] initWithTitle:@"Zockrad"];
    [menu addItemWithTitle:@"Öffnen" action:@selector(showWindow:) keyEquivalent:@""].target = tray;
    [menu addItemWithTitle:@"Downloads" action:@selector(selectItem:) keyEquivalent:@""].target = tray;
    [menu addItemWithTitle:@"Einstellungen" action:@selector(selectItem:) keyEquivalent:@""].target = tray;
    [menu addItem:[NSMenuItem separatorItem]];
    [menu addItemWithTitle:@"Beenden" action:@selector(quit:) keyEquivalent:@""].target = tray;
    tray.item.menu = menu;
    tray.timer = [NSTimer scheduledTimerWithTimeInterval:1 target:tray selector:@selector(refresh:) userInfo:nil repeats:YES];
    [menu release];
    if (tray.item) tray.window.delegate = tray;
    return tray;
}

void removeTray(void *handle) {
    WOZTray *tray = (WOZTray *)handle;
    [tray.timer invalidate];
    tray.timer = nil;
    tray.window.delegate = tray.original;
    if (tray.item) [[NSStatusBar systemStatusBar] removeStatusItem:tray.item];
    tray.item = nil;
    tray.original = nil;
    [tray release];
}
