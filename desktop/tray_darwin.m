#import <Cocoa/Cocoa.h>

extern void krsTrayAction(int actionID);

@interface KRSMenuBarController : NSObject
@property (strong, nonatomic) NSStatusItem *statusItem;
@property (strong, nonatomic) NSMenuItem *autoStartItem;
- (void)setupWithAutoStart:(BOOL)enabled version:(NSString *)version trayIcon:(NSImage *)trayImg;
- (void)menuClicked:(id)sender;
@end

@implementation KRSMenuBarController
- (void)setupWithAutoStart:(BOOL)enabled version:(NSString *)version trayIcon:(NSImage *)trayImg {
    self.statusItem = [[NSStatusBar systemStatusBar] statusItemWithLength:NSSquareStatusItemLength];
    if (self.statusItem.button != nil) {
        if (trayImg != nil) {
            [trayImg setSize:NSMakeSize(18.0, 18.0)];
            [trayImg setTemplate:YES];
            self.statusItem.button.image = trayImg;
            self.statusItem.button.imagePosition = NSImageOnly;
            self.statusItem.button.imageScaling = NSImageScaleProportionallyDown;
            self.statusItem.button.title = @"";
        } else {
            self.statusItem.button.title = @"KR";
        }
        self.statusItem.button.toolTip = @"Khmer Reel Studio — Running in Background";
    }

    NSMenu *menu = [[NSMenu alloc] init];

    NSMenuItem *openItem = [[NSMenuItem alloc] initWithTitle:@"Open Khmer Reel Studio" action:@selector(menuClicked:) keyEquivalent:@""];
    openItem.tag = 1;
    openItem.target = self;
    [menu addItem:openItem];

    NSMenuItem *browserItem = [[NSMenuItem alloc] initWithTitle:@"Open in Web Browser" action:@selector(menuClicked:) keyEquivalent:@""];
    browserItem.tag = 2;
    browserItem.target = self;
    [menu addItem:browserItem];

    NSMenuItem *docsItem = [[NSMenuItem alloc] initWithTitle:@"Open Quick-Start Guide" action:@selector(menuClicked:) keyEquivalent:@""];
    docsItem.tag = 3;
    docsItem.target = self;
    [menu addItem:docsItem];

    [menu addItem:[NSMenuItem separatorItem]];

    self.autoStartItem = [[NSMenuItem alloc] initWithTitle:@"Auto-Start on Login" action:@selector(menuClicked:) keyEquivalent:@""];
    self.autoStartItem.tag = 4;
    self.autoStartItem.target = self;
    self.autoStartItem.state = enabled ? NSControlStateValueOn : NSControlStateValueOff;
    [menu addItem:self.autoStartItem];

    NSString *updateTitle = [NSString stringWithFormat:@"Check for Updates (%@)", version];
    NSMenuItem *updateItem = [[NSMenuItem alloc] initWithTitle:updateTitle action:@selector(menuClicked:) keyEquivalent:@""];
    updateItem.tag = 5;
    updateItem.target = self;
    [menu addItem:updateItem];

    NSMenuItem *restartItem = [[NSMenuItem alloc] initWithTitle:@"Restart Khmer Reel Studio" action:@selector(menuClicked:) keyEquivalent:@""];
    restartItem.tag = 7;
    restartItem.target = self;
    [menu addItem:restartItem];

    [menu addItem:[NSMenuItem separatorItem]];

    NSMenuItem *quitItem = [[NSMenuItem alloc] initWithTitle:@"Quit Khmer Reel Studio" action:@selector(menuClicked:) keyEquivalent:@""];
    quitItem.tag = 6;
    quitItem.target = self;
    [menu addItem:quitItem];

    self.statusItem.menu = menu;
}

- (void)menuClicked:(id)sender {
    NSMenuItem *item = (NSMenuItem *)sender;
    if (item.tag == 4) {
        item.state = (item.state == NSControlStateValueOn) ? NSControlStateValueOff : NSControlStateValueOn;
    }
    krsTrayAction((int)item.tag);
}
@end

static void krsEnableNativeFullscreen(void) {
    for (NSWindow *win in [NSApp windows]) {
        if ((win.styleMask & NSWindowStyleMaskTitled) != 0) {
            win.styleMask |= NSWindowStyleMaskResizable;
            win.collectionBehavior |= NSWindowCollectionBehaviorFullScreenPrimary;
            NSButton *zoomBtn = [win standardWindowButton:NSWindowZoomButton];
            if (zoomBtn != nil) {
                [zoomBtn setEnabled:YES];
            }
        }
    }
}

static KRSMenuBarController *krsTrayCtrl = nil;

void krsInitMenuBar(int autoStartEnabled, const char *versionCStr, const void *trayIconBytes, int trayIconLen, const void *appIconBytes, int appIconLen) {
    NSString *ver = [NSString stringWithUTF8String:versionCStr];
    NSData *trayData = (trayIconBytes != NULL && trayIconLen > 0) ? [NSData dataWithBytes:trayIconBytes length:(NSUInteger)trayIconLen] : nil;
    NSData *appData = (appIconBytes != NULL && appIconLen > 0) ? [NSData dataWithBytes:appIconBytes length:(NSUInteger)appIconLen] : nil;

    dispatch_async(dispatch_get_main_queue(), ^{
        if (appData != nil) {
            NSImage *appImg = [[NSImage alloc] initWithData:appData];
            if (appImg != nil) {
                [NSApp setApplicationIconImage:appImg];
            }
        }
        krsEnableNativeFullscreen();
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW, (int64_t)(0.35 * NSEC_PER_SEC)), dispatch_get_main_queue(), ^{
            krsEnableNativeFullscreen();
        });
        if (krsTrayCtrl == nil) {
            NSImage *trayImg = (trayData != nil) ? [[NSImage alloc] initWithData:trayData] : nil;
            krsTrayCtrl = [[KRSMenuBarController alloc] init];
            [krsTrayCtrl setupWithAutoStart:(autoStartEnabled != 0) version:ver trayIcon:trayImg];
        }
    });
}
