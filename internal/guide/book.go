package guide

// The book: everything a new user needs, in the order they need it. Keep every command true:
// each one here is in the zex documentation or was run on Zainium OS.

// Block is one piece of a chapter.
type Block struct {
	Kind BlockKind
	Text string // paragraph, heading or tip text; for a command, the command itself
	Note string // for a command: what it does
	Open Opener // for an action: what the button opens
}

type BlockKind int

const (
	Para BlockKind = iota
	Heading
	Command
	Tip
	Action
)

// Opener is something a button can open.
type Opener struct {
	Label string
	Argv  []string
}

// Chapter is one page of the book.
type Chapter struct {
	Title  string
	Short  string // one line under the title in the list
	Blocks []Block
}

func p(t string) Block         { return Block{Kind: Para, Text: t} }
func h(t string) Block         { return Block{Kind: Heading, Text: t} }
func cmd(c, note string) Block { return Block{Kind: Command, Text: c, Note: note} }
func tip(t string) Block       { return Block{Kind: Tip, Text: t} }
func open(label string, argv ...string) Block {
	return Block{Kind: Action, Open: Opener{Label: label, Argv: argv}}
}

const (
	site     = "https://zainiumdynamics.tech"
	firefox  = "org.mozilla.firefox"
	docsURL  = site + "/docs"
	helpURL  = site + "/community"
	dhsURL   = site + "/dhs"
	zexURL   = site + "/docs/zex"
	startURL = site + "/docs/getting-started"
)

// Book is the guide, chapter by chapter.
var Book = []Chapter{
	{
		Title: "Start here",
		Short: "What Zainium OS is and what is different",
		Blocks: []Block{
			p("Welcome to Zainium OS. This guide stays here for you: open it from Applications whenever you need it."),
			p("Zainium OS is an independent Linux system. It is not based on another distribution, and a few things work differently from Ubuntu, Fedora or Mint. This book explains them, one chapter at a time."),
			h("The four things that are different"),
			p("1. The system cannot be broken by accident. Its base is sealed: no program can change it while it runs, not even one running as root."),
			p("2. elevate replaces sudo. Commands that change the system start with elevate, and it asks for your password."),
			p("3. zex is the package manager for command line programs. Desktop apps come from the COSMIC Store."),
			p("4. There is no /usr, /etc or /bin at the root. The system lives in /overlayer. Programs written for other Linux systems still find what they need."),
			tip("Your own files in your home folder are yours, as on any computer. Nothing the system does touches them."),
		},
	},
	{
		Title: "The desktop",
		Short: "Dock, panel, launcher and shortcuts",
		Blocks: []Block{
			p("Zainium OS uses the COSMIC desktop. The dock at the bottom holds your apps, the panel at the top shows the time, network, sound and power."),
			h("Keyboard shortcuts"),
			cmd("Super", "Open the launcher: type the name of an app and press Enter"),
			cmd("Super + T", "Open a terminal"),
			cmd("Super + M", "Make the window full size, press again to go back"),
			cmd("Super + Y", "Turn tiling on or off: windows sit side by side"),
			tip("Super is the key with the Windows logo on most keyboards."),
			h("Turning off"),
			p("Click the power icon at the top right of the panel to log out, restart or shut down."),
		},
	},
	{
		Title: "Apps and the Store",
		Short: "Firefox, the COSMIC Store and Flathub",
		Blocks: []Block{
			p("Firefox is already installed. More apps are in the COSMIC Store, which installs them from Flathub. You do not need a terminal for this."),
			open("Open Firefox", "flatpak", "run", firefox),
			open("Open the Store", "cosmic-store"),
			h("From the terminal"),
			p("The Store and these commands do the same thing. Find the name of an app on flathub.org."),
			cmd("elevate flatpak install flathub org.libreoffice.LibreOffice", "Install an app, here LibreOffice"),
			cmd("flatpak list --app", "List the installed apps"),
			cmd("elevate flatpak uninstall org.libreoffice.LibreOffice", "Remove an app"),
			tip("Apps update from the Store. They are kept apart from the system, so an app can never damage it."),
		},
	},
	{
		Title: "Installing programs with zex",
		Short: "Command line programs and libraries",
		Blocks: []Block{
			p("zex installs command line programs and libraries. It takes Zainium's own signed packages first, and can also take packages from Void, Alpine and Chimera Linux, adapted to Zainium."),
			p("Before it changes anything, zex checks every package and every library the program needs. If something cannot be found, it tells you and changes nothing."),
			h("Find and install"),
			cmd("zex search htop", "Search every source for a program"),
			cmd("elevate zex install htop", "Install it"),
			cmd("elevate zex remove htop", "Remove it again"),
			h("Look around"),
			cmd("zex inspect htop", "Version, files and libraries of a package"),
			cmd("zex depends htop", "What a package needs"),
			cmd("zex why ncurses", "What needs a package"),
			cmd("zex history", "Everything installed, removed and upgraded"),
			h("Keep a version"),
			cmd("elevate zex pin htop", "Hold a package at its version through updates"),
			cmd("elevate zex unpin htop", "Let it update again"),
			open("All zex commands (website)", "xdg-open", zexURL),
		},
	},
	{
		Title: "Keeping it up to date",
		Short: "Updates, the kernel, and going back",
		Blocks: []Block{
			p("Zainium OS is a rolling release: you install it once and it stays current. There is no new version to install, only updates."),
			cmd("elevate zex update", "Update your programs, the base and the kernel"),
			p("When a newer kernel is ready, zex asks: upgrade the kernel and its modules too? Answer y. The kernel and its drivers always come together, so your network, sound and graphics keep working."),
			cmd("elevate zex kernel --u", "Update only the kernel and its drivers"),
			p("Base updates are downloaded while you work and applied at the next start, behind the splash screen. If one fails, it is undone and the system starts as before."),
			h("Going back"),
			cmd("zex rollback --list", "The changes to your programs that can be undone"),
			cmd("elevate zex rollback <tx_id>", "Undo one of them"),
			cmd("elevate zex syshub --rollback", "Undo the last base update, at the next start"),
			cmd("elevate zex kernel --rollback", "Start the previous kernel again"),
			tip("If the computer does not start after a kernel update, hold any key while it starts. The boot menu appears: choose Zainium OS (Fallback Kernel)."),
		},
	},
	{
		Title: "elevate instead of sudo",
		Short: "Running commands as administrator",
		Blocks: []Block{
			p("On other Linux systems you type sudo. On Zainium OS you type elevate. It asks for your own password, like sudo."),
			p("sudo and su are not on the system, so typing either says \"command not found\". That is expected, not a fault: use elevate instead."),
			p("As you type your password, each letter shows as an asterisk. elevate then remembers it for a few minutes, so a run of commands only asks once."),
			cmd("elevate zex install htop", "An example: install a program as administrator"),
			p("Even with elevate, the base of the system cannot be changed. A command like this is refused, on purpose:"),
			cmd("elevate rm -rf /overlayer/syshub", "Refused: the base is protected, even for root"),
			h("A shorter name, and editing files"),
			cmd("elev zex install htop", "elev is a short name for elevate, and does the same thing"),
			cmd("vielev /overlayer/syshub/etc/hosts", "Change a system file as administrator, the safe way: it opens the file in your editor and saves it back, like sudoedit"),
			tip("If a guide on the internet says sudo, use elevate instead. If it says to change files in /usr, that is not needed here: install the program with zex."),
		},
	},
	{
		Title: "Where things are",
		Short: "Your files, and the layers of the system",
		Blocks: []Block{
			p("Your files are in your home folder, /home/<your name>, as on any Linux system. Open Files from the dock to see them."),
			open("Open Files", "cosmic-files"),
			h("The system: /overlayer"),
			p("There is no /usr, /etc or /bin at the root. The whole system lives in /overlayer, in three layers, each with one owner:"),
			cmd("/overlayer/syshub", "The base system. Sealed: it changes only through updates"),
			cmd("/overlayer/zexlib", "The programs you install with zex"),
			cmd("/overlayer/zaisys", "The kernel and boot files"),
			p("At start the layers are joined into one view, so the programs you install appear next to the base without ever writing into it."),
			p("Programs made for other Linux systems look for /usr, /etc and /bin. Zainium points them to the right place while they run, so they work."),
			cmd("ls /overlayer", "Look at the layers yourself"),
			h("Base, or something you added?"),
			p("When the layers are joined, a program you install with zex sits in /overlayer/syshub next to the base, so looking at the folder will not tell them apart. The file is not in the base: it lives in the zexlib layer, stacked on top, and the base is never written into. Install vim, for example, and it runs from /overlayer/syshub/bin/vim but is really a package in zexlib."),
			cmd("zex export", "The programs you have installed"),
			cmd("zex inspect vim", "A program's version, its files and the libraries it needs"),
			p("The base stays exactly as it shipped, sealed and fs-verity checked. To see it on its own, start the computer with zainium.overlay=off: only the base is there, with none of your installs stacked on top."),
			p("This layout is an open standard, the Dualayer Hierarchy Standard (DHS), that any Linux system can use."),
			open("Read about DHS", "xdg-open", dhsURL),
		},
	},
	{
		Title: "Settings and hardware",
		Short: "Wi-Fi, screen, sound, keyboard, users",
		Blocks: []Block{
			p("Settings has Wi-Fi, displays, sound, Bluetooth, keyboard layout, users, date and time."),
			open("Open Settings", "cosmic-settings"),
			h("Graphics"),
			p("Intel and AMD graphics work out of the box. NVIDIA cards use the open nouveau driver. On a computer with both a built-in and an NVIDIA graphics, connecting the screen to the motherboard's video port uses the built-in graphics, which is often smoother."),
			h("Printers"),
			p("Printing is not supported yet. It is being added to the base system and will come with a normal update, without anything to install."),
			h("Wi-Fi and Bluetooth"),
			p("Click the network or Bluetooth icon in the panel to connect. If a device does not work, please tell us which one it is: support for more hardware is added with your reports."),
		},
	},
	{
		Title: "Programs from other systems",
		Short: "glibc programs next to musl",
		Blocks: []Block{
			p("Zainium OS is built on the musl C library. Many programs made for Ubuntu or Fedora need glibc instead. Install glibc once and they run next to the rest of the system, without touching it."),
			cmd("elevate zex install glibc", "Install glibc"),
			cmd("elevate zex install glibc-toolchain", "And its compiler, to build programs for glibc"),
			p("Each C library keeps its own files in its own place, so neither can break the other."),
			tip("Desktop apps are easiest from the Store (Flatpak): they bring everything they need with them."),
		},
	},
	{
		Title: "When something goes wrong",
		Short: "The boot menu, safe start, repairs",
		Blocks: []Block{
			h("Black screen after the boot menu"),
			p("Hold any key while the computer starts to get the boot menu. Press E on Zainium OS, remove the words quiet splash, add nomodeset, and press F10 to start. Then tell us what you see."),
			h("The system does not start after an update"),
			p("In the boot menu, choose Zainium OS (Fallback Kernel). It starts the kernel you had before."),
			h("No network or sound after an update"),
			p("Undo the last base update, then restart. Everything is as it was before the update."),
			cmd("elevate zex syshub --rollback", "Undo the last base update, at the next start"),
			h("A program you installed broke something"),
			p("The base can always start without your programs. Press E in the boot menu and add this to the line that starts the kernel:"),
			cmd("zainium.overlay=off", "Start with the base only, then remove the program that caused the problem"),
			h("Check and repair"),
			cmd("elevate zex doctor", "Check the packages, the base, musl and glibc"),
			cmd("elevate zex doctor --fix", "Repair what it finds"),
		},
	},
	{
		Title: "Getting help",
		Short: "Documentation, community, reporting problems",
		Blocks: []Block{
			p("The full documentation is on the website, in plain English."),
			open("Documentation", "xdg-open", docsURL),
			open("Getting started", "xdg-open", startURL),
			p("Found a problem or have a question? Tell us what computer you have, what you did and what you saw. Every report helps."),
			open("Community and reporting problems", "xdg-open", helpURL),
		},
	},
}
