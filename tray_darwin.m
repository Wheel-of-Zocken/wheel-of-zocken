//go:build darwin && cgo

#import <Cocoa/Cocoa.h>

// Share WebKit's NSApplication and keep its existing delegate for all events
// except closing the main window. The projector runs in a separate process.
@interface WOZTray : NSObject <NSWindowDelegate>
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
- (void)quit:(id)sender {
    // Let webview.Run return so that Go can stop the controller and transfers.
    [NSApp stop:nil];
}
@end

void *installTray(void *window) {
    WOZTray *tray = [WOZTray new];
    tray.window = (NSWindow *)window;
    tray.original = tray.window.delegate;
    tray.item = [[NSStatusBar systemStatusBar] statusItemWithLength:NSSquareStatusItemLength];
    NSImage *icon = [[NSApp applicationIconImage] copy];
    icon.size = NSMakeSize(18, 18);
    tray.item.button.image = icon;
    [icon release];
    tray.item.button.toolTip = @"Wheel of Zocken";
    NSMenu *menu = [[NSMenu alloc] initWithTitle:@"Wheel of Zocken"];
    [menu addItemWithTitle:@"Öffnen" action:@selector(showWindow:) keyEquivalent:@""].target = tray;
    [menu addItem:[NSMenuItem separatorItem]];
    [menu addItemWithTitle:@"Beenden" action:@selector(quit:) keyEquivalent:@""].target = tray;
    tray.item.menu = menu;
    [menu release];
    if (tray.item) tray.window.delegate = tray;
    return tray;
}

void removeTray(void *handle) {
    WOZTray *tray = (WOZTray *)handle;
    tray.window.delegate = tray.original;
    if (tray.item) [[NSStatusBar systemStatusBar] removeStatusItem:tray.item];
    tray.item = nil;
    tray.original = nil;
    [tray release];
}
