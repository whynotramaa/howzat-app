# Components

Import from `src/all.ts`, or from `src/ui` when no pack is needed. The running gallery (`npm run dev`) shows every one.

## Core

| File | Parts |
|---|---|
| `host` | `Host` (theme, accent, overlay layer), `Portal` |
| `layout` | `Screen Section Col Line IconText Setting More` |
| `actions` | `Button IconButton ButtonGroup HoldButton SlideToConfirm Toggle ToggleGroup CopyButton` |
| `forms` | `Field Input Textarea SearchField CodeInput Checkbox Switch RadioGroup ChoiceCards NumberStepper Rating Select Combobox NativeSelect FileDrop SwipeRow` |
| `pickers` | `Slider RangeSlider Ruler Wheel WheelSet TimeWheels ClockDial DateStrip Calendar DatePicker` |
| `keypad` | `Keypad AmountDisplay ScorePad Kbd` |
| `nav` | `BottomNav TopBar RoundButton Segmented Tabs FolderTabs RoundStrip Steps Breadcrumb Pagination Sidebar` |
| `overlay` | `Sheet Drawer Dialog AlertDialog Popover DropdownMenu ContextMenu Menubar Tooltip HoverCard Command Toaster` |
| `display` | `Card Badge Avatar AvatarStack Items Item Separator Collapsible Accordion DataTable Carousel AspectRatio ScrollFade Skeleton Spinner Progress Alert Empty Figure Roll Stat Timeline Resizable AnimateList` |
| `charts` | `BarChart LineChart Gauge Ring Heatmap SegmentMeter UsualRange SplitBar ShotMap Spark` |
| `chat` | `MessageList Bubble Marker Typing Attachment MessageBar` |
| `media` `status` | `VoiceRecorder NotePlayer`, `LivePill SyncPill AttendanceGrid` |
| `art` `cover` `glow` `qr` | `Art Reel SpinBall CoinToss GroundReveal`, `Cover`, `Glow Wash`, `QrView` |

## Packs

| Pack | Parts |
|---|---|
| sport | `MatchTicket Strip Podium LeaderRow PlayerCard Bracket Formation LotCard BidButton Crest TierBadge SkillTag` |
| social | `Post Composer Byline RichText MediaGrid LinkCard Quoted Poll StoryRail StoryViewer Reactions LikeButton SaveButton FollowButton PersonRow ProfileHead NewPosts` |
| news | `LeadStory StoryRow Ranked10 Breaking Topics Article PullQuote FactBox ReadingBar TextSize ListenRow LiveBlog` |
| money | `Balance QuickActions PayCard TxnDay TxnRow PayTo Exchange SplitBill Receipt Tracker Budget` |
| school | `Timetable Quiz FlashCard LessonPath StreakWeek Homework GradeRow` |

## Which one

| You need | Use | Not |
|---|---|---|
| 2 to 4 views of the same thing | `Segmented` | `Tabs` |
| Separate content | `Tabs` | `Segmented` |
| A rough amount | `Slider`, `Ruler` | `Input` |
| An exact amount | `Keypad` | `Slider` |
| A date within two weeks | `DateStrip` | `Calendar` |
| To be sure they meant it | `HoldButton`, then `SlideToConfirm` if it cannot be undone | a dialog |
| To undo | a toast with Undo | a dialog before |
| A choice on a phone | `Sheet` | `Dialog` |
| One number against normal | `UsualRange` | `Gauge` |
| A share of a whole | `Gauge`, `Ring` | a pie |
| Something countable | `SegmentMeter` | `Progress` |

## Beside shadcn/ui

| shadcn | Here | | shadcn | Here |
|---|---|---|---|---|
| accordion | `Accordion` | | item | `Item` |
| alert | `Alert` | | kbd | `Kbd` |
| alert-dialog | `AlertDialog` | | label | inside `Field` |
| aspect-ratio | `AspectRatio` | | marker | `Marker` |
| attachment | `Attachment` | | menubar | `Menubar` |
| avatar | `Avatar` | | message, scroller | `MessageList` |
| badge | `Badge` | | native-select | `NativeSelect` |
| breadcrumb | `Breadcrumb` | | navigation-menu | `Sidebar`, `BottomNav` |
| bubble | `Bubble` | | pagination | `Pagination` |
| button, group | `Button`, `ButtonGroup` | | popover | `Popover` |
| calendar | `Calendar` | | progress | `Progress` |
| card | `Card` | | radio-group | `RadioGroup` |
| carousel | `Carousel` | | resizable | `Resizable` |
| chart | `charts` | | scroll-area | `ScrollFade` |
| checkbox | `Checkbox` | | select | `Select` |
| collapsible | `Collapsible` | | separator | `Separator` |
| combobox | `Combobox` | | sheet, drawer | `Sheet`, `Drawer` |
| command | `Command` | | sidebar | `Sidebar` |
| context-menu | `ContextMenu` | | skeleton, spinner | `Skeleton`, `Spinner` |
| dialog | `Dialog` | | slider | `Slider`, `RangeSlider` |
| dropdown-menu | `DropdownMenu` | | sonner, toast | `Toaster` |
| empty | `Empty` | | switch | `Switch` |
| field, form | `Field` | | table | `DataTable` |
| hover-card | `HoverCard` | | tabs | `Tabs`, `Segmented`, `FolderTabs` |
| input, group | `Input` | | textarea | `Textarea` |
| input-otp | `CodeInput` | | toggle, group | `Toggle`, `ToggleGroup` |
| | | | tooltip | `Tooltip` |

Not here: right-to-left direction, a wide-screen mega menu, and a form validation library. `Field` shows an error; deciding that there is one is the app's job.

## Adding a part

1. Core if two packs would use it. Otherwise the pack.
2. Props say meaning (`tone="warn"`), not looks (`color="orange"`).
3. It must work with a keyboard, a thumb, a screen reader and reduced motion.
4. Add a `Spec` to the gallery with one line on how it behaves, and a row here.
