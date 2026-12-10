// Every string the UI shows, in English and in the lexicon's terms
// (module_ui_words, MS §10): no component writes a sentence of its own.
// Each screen's strings are added here by the work that builds the screen
// (a shared list). A value placed in a message goes through fill(), as
// text: Vue's text interpolation then shows it, never as markup.
// @spec-link [[module_ui_words]]

export const messages = {
  app: {
    name: "arch_gm",
  },

  // Home (screens/home): the games and the scenarios.
  home: {
    title: "arch_gm",
    tagline:
      "A teaching game about service architecture and SRE: run a service, keep its customers, watch the money.",
    gamesHeading: "Games",
    columnScenario: "Scenario",
    columnGame: "Game",
    columnStatus: "Status",
    columnTime: "Game time",
    columnActions: "Actions",
    chipWaiting: "Waiting for its player",
    chipPlayed: "Being played",
    chipWon: "Ended · won",
    chipLost: "Ended · lost",
    lineWaiting: "The clock is stopped. It resumes at x1.",
    lineBrowser: "Being played in a browser. A closed tab frees it within 30 seconds.",
    lineThisTab: "Being played from this tab. Unless you return, it is left within 30 seconds.",
    lineElsewhere: "Being played from the command line or by an agent.",
    resume: "Resume",
    returnToGame: "Return to the game",
    watch: "Watch",
    review: "Review",
    delete: "Delete",
    resumeLabel: "Resume {game}",
    returnLabel: "Return to the game {game}",
    watchLabel: "Watch {game}",
    reviewLabel: "Review {game}",
    deleteLabel: "Delete {game}",
    deleted: "Game {game} deleted.",
    gone: "Game {game} is no longer on this server.",
    refreshFailed: "Could not refresh the games; the list may be out of date.",
    gamesNotLoaded: "Could not load the games.",
    scenariosHeading: "Scenarios",
    firstGame:
      "Pick a scenario and read its briefing. Your game starts when you start it, and you can leave and resume it later.",
    readBriefing: "Read the briefing",
    readBriefingLabel: "Read the briefing: {title}",
    scenariosNotLoaded: "Could not load the scenarios.",
    noScenarios:
      "No scenarios found. The server lists the scenarios in its scenarios folder that load.",
    noScenariosHintBefore: "Authors: put a scenario in the server's scenarios folder (",
    noScenariosFolder: "scenarios/",
    noScenariosHintMiddle: " unless the server was started with ",
    noScenariosFlag: "--scenarios",
    noScenariosHintAfter: ") and check it with ",
    noScenariosCommand: "archgm validate",
    noScenariosHintEnd: ". A scenario that does not load is reported on the server's console.",
    unreachable: "The server cannot be reached right now.",
  },

  // The delete dialog (screens/home, Delete Dialog).
  deleteDialog: {
    title: "Delete game {game}?",
    body: "Its save is deleted. This cannot be undone.",
    cancel: "Cancel",
    delete: "Delete",
    nowPlayed: "{game} is now being played. A game being played cannot be deleted.",
  },

  // The briefing page and its in-game drawer (screens/briefing).
  briefing: {
    title: "{title} · Briefing · arch_gm",
    eyebrow: "Scenario",
    briefingHeading: "Briefing",
    objectivesHeading: "Objectives",
    start:
      "The clock starts at x1 as soon as you start. There is no pause: leaving the game stops the clock, and you can resume it later from your games.",
    startButton: "Start the game",
    back: "Back",
    notLoaded: "Could not load the briefing.",
    notFound: "No scenario {scenario} here. It may have been removed, or it no longer loads.",
    backToGames: "Back to games",
    joinedFirst:
      "Someone else joined the game {game} before you could, so it is theirs. You can watch it from your games.",
    leftBehind:
      "The game {game} was created but could not be started. It waits in your games list, where you can resume or delete it.",
    unreachable: "The server cannot be reached right now.",
    close: "Close",
    closeLabel: "Close the briefing",
    running: "The game keeps running while you read.",
  },

  // The dates of a scenario (screens/home, Scenarios: Dates; screens/briefing,
  // Page: Dates): the arrow is hidden, the words " to " are read.
  dates: {
    arrow: "→",
    to: " to ",
  },

  // Objectives in words (screens/briefing, Objective Wording).
  objectives: {
    survive: "Survive to the end without going bankrupt",
    customerCount: "At least {customers} on {on}",
    customer: "customer",
    customers: "customers",
    keepCashAbove: "Keep cash above {amount}",
    unknown: "Objective: ",
  },

  // A game's outcome in words, short form for home's status line
  // (screens/result, Outcome Wording).
  outcomes: {
    wonAtEnd: "All objectives met.",
    bankrupt: "Bankrupt: cash fell below the overdraft.",
    objectiveFailed: "Objective {n} failed: {objective}.",
    objectiveFailedBare: "Objective {n} failed.",
    lostAtEnd: "Not every objective was met at the end.",
    won: "Won.",
    lost: "Lost.",
  },

  // The result (screens/result): a game's end, and its outcome in words,
  // long form (Outcome Wording).
  result: {
    title: "{outcome} · {game} · arch_gm",
    eyebrow: "Result",
    separator: " · ",
    ended: "ended ",
    won: "Won",
    lost: "Lost",
    wonAtEnd: "Every objective was met at the end of the scenario.",
    bankrupt: "Bankrupt on {instant}: cash fell below the overdraft.",
    objectiveFailed: "Objective {n} failed on {instant}: {objective}.",
    objectiveFailedBare: "Objective {n} failed on {instant}.",
    lostAtEnd: "Not every objective was met at the end.",
    sameTick: "On the same tick: ",
    sameTickObjective: "objective {n} failed",
    sameTickJoin: "; ",
    sameTickEnd: ".",
    objectivesHeading: "Objectives",
    unresolvedNote: "The game ended before this could be judged.",
    customersHeading: "Customers",
    customersCaption: "Customers and MRR by segment",
    atStart: "At the start",
    atEnd: "At the end",
    rowWon: "Won",
    lostUnhappy: "Lost, unhappy with the service",
    lostOther: "Lost for other reasons",
    notWon: "Not won",
    mrrStart: "MRR at the start",
    mrrEnd: "MRR at the end",
    moneyHeading: "Money",
    cash: "Cash at the end",
    lowest: "Lowest cash reached",
    unbilled: "Unbilled hosting at the end",
    mrr: "MRR at the end",
    seeFinal: "See the final game screen",
    backToGames: "Back to games",
    notLoaded: "Could not load the result.",
    notEnded: "This game has not ended yet, so it has no result.",
    openGame: "Open the game",
  },

  // The connection flow's Server unreachable banner on the pages outside
  // the game (flows/connection, Server Unreachable; screens/game, Banners).
  unreachable: {
    region: "Connection",
    lead: "Server unreachable.",
    text: "Cannot reach the server at {address}. Is the game server still running?",
    next: "Next try in {seconds} s.",
    trying: "Trying again…",
    retry: "Retry now",
  },

  // The game screen (screens/game): its title, top bar, banners and rail.
  game: {
    title: "{title} — arch_gm",
    titleFiring: "({n}) ▲ {title} — arch_gm",
    titleNotFound: "Game not found · arch_gm",
    titleNotLoaded: "Could not load the game · arch_gm",
    brand: "arch_gm",
    brandLabel: "arch_gm, games list",
    brandLabelLeaves: "arch_gm, games list. Leaves the game.",
    titleName: "{title}, game {game}",
    titleDescription: "Opens the briefing.",
    terms: "Terms",
    projection: "Projection",
    view: "View",
    viewTerms: "Terms",
    viewProjection: "Projection display",
    leave: "Leave game",
    leaveDescription: "Stops the clock. The game resumes from the games list.",
    reconnecting: "Reconnecting…",
    loadingGame: "Loading the game…",
    notLoaded: "Could not load the game.",
    notFound: "Game not found.",
    notFoundText: "There is no game {game} on this server. It may have been deleted.",
    backToGames: "Back to games",
    mapHeading: "Map",
    noticesHeading: "Notices",
    noticesZone: "Game time, UTC",
    railLabel: "Business and details",
    businessHeading: "Business",
    objectivesHeading: "Objectives",
    tabsLabel: "Details",
    tabs: {
      box: "Box",
      costs: "Costs",
      customers: "Customers",
      offers: "Offers",
      alerts: "Alerts",
    },
    badgeFiring: "▲ {n}",
    badgeAcknowledged: "△ {n}",
    tabFiring: "{tab}, {n} firing",
    tabAcknowledged: "{tab}, {n} firing, acknowledged",
    customers: "Customers",
    mrr: "MRR",
    cash: "Cash",
    overdraft: "overdraft",
    monthlyCost: "Monthly cost",
    objectiveName: "Objective {n}: {objective}. {status}.",
    objectiveStatus: {
      pending: "○ PENDING",
      met: "● MET",
      failed: "◆ FAILED",
      unresolved: "– UNRESOLVED",
    },
    objectiveStatusWord: {
      pending: "Pending",
      met: "Met",
      failed: "Failed",
      unresolved: "Unresolved",
    },
  },

  // The map (screens/game, Map).
  map: {
    label: "Map",
    boxName: "{label}, {kind}, size {size}, {vcpu} vCPU, {ram}.",
    sizeLine: "{size} · {vcpu} vCPU · {ram}",
    notMonitored: "⊘ not monitored",
    notMonitoredName: "Not monitored.",
    noAlert: "No alert.",
    alertFiring: "Alert firing: {rules}.",
    alertAcknowledged: "Alert acknowledged: {rules}.",
    restarting: "Restarting",
    resizing: "Resizing to {size}",
    actionName: "{action}, up at {time}.",
    progressName: "{action} {label}",
    upAt: "Up at {time}",
    // A segment's kind: the tag upper-cased, the accessible name's word; a
    // kind not listed shows its id.
    segmentKinds: { self_serve: "SELF-SERVE", contract: "CONTRACT" } as Readonly<
      Record<string, string>
    >,
    segmentKindNames: { self_serve: "self-serve", contract: "contract" } as Readonly<
      Record<string, string>
    >,
    segmentLocal: "{time} local {offset}",
    segmentName: "{label}, {kind} segment, {count}, local time {time}. Opens the Customers tab.",
    linesLead: "Lines, in the direction of requests:",
    line: "{from} to {to}, not monitored.",
    key: {
      noDataGlyph: "⊘",
      noData: "no data",
      notMonitoredGlyph: "⊘",
      notMonitored: "not monitored",
      firingGlyph: "▲",
      firing: "firing",
      acknowledgedGlyph: "△",
      acknowledged: "acknowledged",
      separator: " · ",
      dots: "Moving dots",
      dotsReduced: "Dots stay still while your system asks for reduced motion.",
    },
  },

  // The Costs tab (screens/costs).
  costs: {
    monthlyCost: "Monthly cost",
    hosting: "Hosting",
    box: "Box",
    size: "Size",
    perMonth: "Per month",
    selected: "Selected: ",
    hostingTotal: "Hosting total",
    expenses: "Recurring expenses",
    expense: "Expense",
    noExpenses: "No recurring expenses.",
    expensesTotal: "Expenses total",
    totalMonthly: "Total monthly cost",
    unbilled: "Unbilled hosting",
    unbilledHint: "Hosting used this month, billed on the 1st of next month.",
    unbilledSubject: "unbilled hosting",
    ledger: "Ledger",
    time: "Time (UTC)",
    kind: "Kind",
    label: "Label",
    amount: "Amount",
    kinds: {
      subscription_revenue: "Subscription revenue",
      hosting_charge: "Hosting charge",
      recurring_expense: "Recurring expense",
      invoice_payment: "Invoice payment",
      refund: "Refund",
      offer_payment: "Offer payment",
    } as Readonly<Record<string, string>>,
    // When an expense line is paid, shown once a line is not due on the 1st.
    dues: {
      first_of_month: "paid on the 1st",
      last_working_day: "paid on the last working day",
    } as Readonly<Record<string, string>>,
    amountIn: "+{amount}",
    ledgerEmpty:
      "No money has moved yet. Revenue, invoices, hosting and expenses are entered as they fall due.",
    ledgerNotLoaded: "Could not load the ledger.",
  },

  // The Customers tab (screens/customers-and-cash).
  customers: {
    customers: "Customers",
    customersSubject: "customers",
    segments: "Segments",
    customer: "customer",
    customersWord: "customers",
    price: "Price",
    priceValue: "{amount} a month per customer",
    priceYearValue: "{amount} a year per customer",
    segmentMrr: "MRR",
    localTime: "Local time",
    localValue: "{time} {offset}",
    wonPush: "Won from marketing pushes",
    segmentCaption: "Customers in {segment}",
    segmentSubject: "customers in {segment}",
    contractCaption: "Accounts in {segment}",
    contractSubject: "accounts in {segment}",
    accounts: "Accounts",
    accountsHintBefore: "Soonest renewal first. An account's ",
    accountsHintTerm: "outlook",
    accountsHintAfter: " shows 30 days before its renewal.",
    outlookName: "Renewal outlook: ",
    outlooks: { on_track: "○ ON TRACK", at_risk: "△ AT RISK" } as Readonly<Record<string, string>>,
    users: "Users",
    contractValue: "Contract value",
    contractValueYear: "{amount} a year",
    term: "Term",
    termValue: "{months}, renews {date}",
    month: "month",
    months: "months",
    invoicing: "Invoicing",
    showAllAccounts: "Show all {n} accounts",
    showAllLost: "Show all {n} lost accounts",
    showFewer: "Show fewer",
    noAccounts: "No accounts. Accounts join only through offers.",
    noActiveAccount: "No active account. Accounts join only through offers.",
    lost: "Lost",
    lostLine: "Lost {date} · ",
    causes: { unhappy: "unhappy with the service", other: "for other reasons" } as Readonly<
      Record<string, string>
    >,
    tickets: "Tickets",
    ticketsRest: ", last hour",
    ticketsName: "{tickets} in the last hour",
    ticketsUnknown: "Tickets in the last hour: not yet known",
    ticketsCaption: "Tickets from {segment}, last hour",
    ticketsSubject: "tickets from {segment}",
    notYetKnown: "not yet known",
    social: "Social mentions",
    socialName: "{mentions} in the last hour",
    socialUnknown: "Social mentions in the last hour: not yet known",
    socialHint: "Mentions of the company in the last hour, all segments together.",
    socialCaption: "Social mentions, last hour",
    socialSubject: "social mentions",
    mrr: "MRR",
    cash: "Cash",
    cashSubject: "cash",
    overdraft: "Overdraft",
    bankruptcy: "Bankruptcy",
    bankruptcyRest: " if cash falls below {bound}: the game is lost.",
    upcoming: "Next 30 days",
    upcomingHintBefore:
      "Money the company knows will move in the next 30 days. Revenue and hosting are ",
    upcomingHintTerm: "estimates",
    upcomingHintAfter: ": they change as customers come and go.",
    upcomingEmpty: "Nothing is due in the next 30 days.",
    date: "Date",
    movement: "Movement",
    amount: "Amount",
    // Between a movement's kind and its label: "Subscription revenue: Bakeries, billing day 14".
    movementSep: ": ",
    showAllMovements: "Show all {n} movements",
    receivables: "Receivables",
    receivablesEmpty: "No invoice is waiting to be paid.",
    account: "Account",
    issued: "Issued",
    due: "Due",
    inSegment: " · {segment}",
  },

  // The notices strip and each notice in words (screens/game, Notices
  // Strip; Notice Wording).
  notices: {
    collapse: "Collapse",
    expand: "Expand",
    empty:
      "No notices yet. The game's messages appear here, newest first: customers won or lost, bills, actions finished.",
    notLoaded: "Could not load the notices.",
    newOne: "↑ 1 new notice",
    newMany: "↑ {n} new notices",
    older: "Show older notices",
    readBriefing: "Read the briefing",
    critical: "Critical notice: {words}",
    severity: { info: "○ INFO", warning: "△ WARNING", critical: "◆ CRITICAL" },
    customer: "customer",
    customers: "customers",
    gameStarted: "The game has started.",
    customersLost:
      "{customers} in {segment} cancelled their subscription: {unhappy} unhappy with the service, {other} for other reasons.",
    customersLostUnhappy:
      "{customers} in {segment} cancelled their subscription, unhappy with the service.",
    customersLostOther: "{customers} in {segment} cancelled their subscription, for other reasons.",
    customersWon: "{customers} in {segment} subscribed.",
    customersWonPush: "{customers} in {segment} subscribed, from the marketing push.",
    // The billing notice's non-zero parts, in this order, then the balance.
    billing: "Billing: {parts}; cash now {balance}.",
    billingNothing: "Billing: nothing due; cash now {balance}.",
    billingParts: {
      revenue: "revenue {amount}",
      invoice_payments: "invoice payments {amount}",
      charges: "hosting {amount}",
      expenses: "expenses {amount}",
    },
    billingJoin: ", ",
    actionStarted: "{action} of {box} started.",
    actionStartedResize: "{action} of {box} to {size} started.",
    dueUp: " It is due up at {time}.",
    actionCompleted: "{action} of {box} completed; it is up.",
    actions: { restart: "Restart", resize: "Resize" },
    objectiveMet: "Objective {n} met: {objective}.",
    objectiveMetBare: "Objective {n} met.",
    objectiveFailed: "Objective {n} failed: {objective}.",
    objectiveFailedBare: "Objective {n} failed.",
    gameEnded: "The game has ended: {outcome}. {reason}",
    outcomes: { won: "won", lost: "lost" },
    // v0.3's kinds (screens/game, Notice Wording). An offer is named by
    // its title in curly quotes.
    offerReceived: "Offer: “{title}”. Answer by {deadline}.",
    readOffer: "Read the offer",
    offerAccepted: "You accepted the offer “{title}”.",
    offerDeclined: "You declined the offer “{title}”.",
    offerLapsed: "The offer “{title}” lapsed: it was not answered in time.",
    pushAnnounced: "A marketing push for {segment} starts {starts}.",
    pushStarted: "A marketing push for {segment} has started; it runs until {ends}.",
    supportTickets: "{tickets} from {segment} since {since}.",
    socialSpike: "A spike of social mentions: {mentions} in 15 minutes.",
    refundRequested: "{refunds} requested in {segment}: {amount}.",
    renewalOnTrack:
      "{account} in {segment} renews on {renewal}. The account manager expects it to renew.",
    renewalAtRisk:
      "{account} in {segment} renews on {renewal}. The account manager thinks it is at risk.",
    accountRenewed: "{account} in {segment} renewed its contract. Next renewal {next}.",
    accountLostUnhappy:
      "{account} in {segment} did not renew, unhappy with the service. It leaves; invoices already sent will still be paid.",
    accountLostOther:
      "{account} in {segment} did not renew, for other reasons. It leaves; invoices already sent will still be paid.",
    segmentActivated: "{segment} is now a customer segment.",
  },

  // The Formats' words (screens/game, Formats): counts, an account's
  // invoicing, the estimate mark and the time left before a deadline.
  formats: {
    counts: {
      customer: ["customer", "customers"],
      account: ["account", "accounts"],
      user: ["user", "users"],
      ticket: ["ticket", "tickets"],
      mention: ["mention", "mentions"],
      refund: ["refund", "refunds"],
    },
    invoicing: { annual: "Annual", quarterly: "Quarterly", monthly: "Monthly" },
    invoicingTerms: "{invoicing}, {terms}",
    paymentTerms: "net {days}",
    estimate: "estimate",
    timeLeftDays: "{d} d {h} h {m} min left",
    timeLeftHours: "{h} h {m} min left",
    timeLeftMinutes: "{m} min {s} s left",
    timeLeftSeconds: "{s} s left",
    deadlineReached: "deadline reached",
  },

  // The Offers tab (screens/offers): the panel's heading and its empty
  // state; the offers themselves come with chunk 17.
  offers: {
    openBefore: "Open ",
    openTerm: "offers",
    empty:
      "No offer yet. When the game puts an offer to you, the speed drops to x1 and the offer waits here for your answer.",
  },

  // The game clock (screens/game, Top Bar: Clock).
  clock: {
    label: "Game clock",
    local: "{segment} {time} {offset}",
    more: "+{n}",
    // The "+n" button's name opens with its visible text (WCAG 2.5.3, Label in Name).
    moreLabel: "{more}, other segments' local times: {times}",
    progress: "Game progress",
    progressValue: "{now}, from {start} to {end}",
  },

  // The speed control (flows/control-speed).
  speed: {
    label: "Speed",
    ladder: { "1": "x1", "10": "x10", "100": "x100", "1000": "x1000", "10000": "x10,000" },
    runUntil: "Run until",
    target: "target {speed}",
    targetRunUntil: "target run until",
    achieved: "achieved",
    behind: " · behind",
    stopped: "clock stopped",
    heldDescription: "Held at x1 by a firing alert.",
    // Reason lines (flows/control-speed, Reason Lines).
    resumed: "Game resumed at x1.",
    runningMonth: "Running until the end of the month.",
    runningInstant: "Running until {instant}.",
    dropped: "‖ Dropped to x1: alert {rules} fired.",
    droppedMany: "‖ Dropped to x1: alerts {rules} fired.",
    held: "‖ Held at x1 by alert {rules}.",
    heldMany: "‖ Held at x1 by alerts {rules}.",
    heldWord: "Held",
    releasedAck: "Released: alert {rule} acknowledged. Choose a speed.",
    releasedDeleted: "Released: rule {rule} deleted. Choose a speed.",
    resolved: "x1 since alert {rule} fired at {fired}. It resolved at {resolved}.",
    boundMonth: "Run until reached the end of the month. Back at x1.",
    boundInstant: "Run until reached {instant}. Back at x1.",
    boundUnknown: "Run until reached its bound. Back at x1.",
    and: " and ",
    more: "{n} more",
    // The run-until popover (flows/control-speed, Run Until).
    popoverTitle: "Run until",
    popoverText:
      "As fast as this computer allows, until an alert fires or the bound is reached. Then back to x1.",
    monthEnd: "The end of the month",
    chosenInstant: "A chosen instant",
    date: "Date (UTC)",
    time: "Time (UTC)",
    instantHint: "The game ends {end}; a run until a later instant stops there.",
    instantTooEarly: "Choose an instant after the game's current time.",
    run: "Run",
    cancel: "Cancel",
    // The held explanation (flows/control-speed, Held).
    heldTitleBefore: "Speed ",
    heldTitleTerm: "held",
    heldTitleAfter: " at x1",
    heldText:
      "A firing alert holds the speed at x1 until you acknowledge it, delete its rule, or it resolves. Acknowledging does not change the speed: choose one afterwards.",
    fired: "fired {time}",
    acknowledge: "Acknowledge",
    seeRules: "See rules",
  },

  // The game screen's banners (screens/game, Banners).
  banners: {
    region: "Game status",
    watchingLead: "Watching.",
    watchingTerm: "Watching",
    watching:
      "This game is being played elsewhere: from the command line, by an agent or in another tab. You see what its player sees; you cannot change anything.",
    waitingLead: "Waiting for its player.",
    waiting: "Nobody is playing this game: its clock is stopped.",
    waitingLeft:
      "Its player left. The clock is stopped; you can join the game and play it from here.",
    join: "Join game",
    endedWon: "Ended: won.",
    endedLost: "Ended: lost.",
    ended: "This is the game's final screen, read-only.",
    seeResult: "See the result",
    reconnectingLead: "Reconnecting.",
    reconnecting: "The connection to the server dropped.",
    reconnectingPlaying:
      "The game keeps running on the server. If the connection is not back within 30 seconds, the server leaves the game.",
    reconnectingStale: "What you see is from {instant}.",
    leftLead: "Game left.",
    left: "The game stopped without you leaving it: the server restarted, the connection was down for more than 30 seconds, or another client left it. Its clock is stopped where it was.",
    joinAgain: "Join again",
    backToGames: "Back to games",
    connectedAgain: "Connected again.",
    firedWhileDown: "Alert {rule} fired while the connection was down.",
    firedWhileDownMany: "{n} alerts fired while the connection was down.",
  },

  // Skeleton frames' late line (ui_common.css 2, .loading-line).
  loading: "Loading…",
  tryAgain: "Try again",
  // A failed part's Try again while a connection is on its way (screens/game,
  // A Failed Part's Try Again).
  connecting: "Connecting…",
  reconnecting: "Reconnecting…",

  // The page for a path no route matches (flows/home-to-game, Opening the
  // UI: Page not found).
  notFound: {
    title: "Page not found · arch_gm",
    heading: "Page not found",
    text: "There is no page at this address in arch_gm.",
    backToGames: "Back to games",
  },

  // The page shown in place of the app on a forbidden_origin refusal
  // (flows/connection, Refusals in Words: forbidden_origin).
  wrongAddress: {
    title: "Wrong address · arch_gm",
    heading: "Wrong address",
    text: "The server refused this page's address. Open the game at the address the server printed when it started.",
  },

  // The term tip and the glossary drawer (screens/glossary).
  glossary: {
    tipNote: "This game's word, not the trade's.",
    title: "Terms",
    close: "Close",
    lead: "Every game term on screen, with its meaning.",
    filterLabel: "Filter terms",
    count: "{n} terms",
    countFiltered: "{m} of {n} terms",
    empty: "No term matches “{filter}”.",
    listLabel: "Terms list",
    gameWord: "(this game's word)",
  },

  // The data components (ui_common.css 4.6, 4.7, 4.10): a figure the
  // server has no data for is never written as a zero (screens/game, Gauge
  // Values; Box accessible name; Rail: Summary; Reconnecting).
  data: {
    noData: "⊘ no data",
    lastKnown: " · last known",
    alertFiring: "▲",
    alertAcknowledged: "△",
    gaugeValue: "{label} {value}",
    gaugeRange: ", range {range}",
    gaugeGap: ", with minutes of no data",
    gaugeNoData: "{label} no data",
    gaugeLastKnown: "Last known {sentence}",
  },

  // The history chart (screens/box-details, History Chart).
  chart: {
    ranges: { "1h": "1 h", "6h": "6 h", "24h": "24 h", "14d": "14 d" },
    rangeLabel: "Range for {caption}",
    start: "start",
    readout: "{time} · {value}",
    noData: "no data",
    summary: "Last {range} to {time}: min {min}, max {max}, last {last}.",
    summarySince: "Since the start, {instant}: min {min}, max {max}, last {last}.",
    spell: "No data from {from} to {to}.",
    moreSpells: "And {n} earlier gaps.",
    moreSpell: "And 1 earlier gap.",
    notCurrent: "Not current: reconnecting.",
    loading: "Loading…",
    error: "Could not load the {subject} history.",
    tryAgain: "Try again",
    empty: "No history yet: the first minute is recorded at {time}.",
  },

  // The Box tab (screens/box-details, Components and Content; States).
  box: {
    noneBefore: "No ",
    noneTerm: "box",
    noneAfter: " selected. Select a box on the map to see its gauges, its actions and its history.",
    kinds: { server: "server", database: "database" } as Readonly<Record<string, string>>,
    deselect: "Deselect",
    deselectLabel: "Deselect {box}",
    restarting: "Restarting",
    resizing: "Resizing to {size}",
    progress: "{action} · up at {time}",
    progressLabel: "{action}: {box}",
    upAt: "Up at {time}",
    utilisation: "Utilisation",
    cpu: "CPU",
    mem: "MEM",
    range: "Range {range}",
    rangeNoData: "No data",
    actions: "Actions",
    reconnecting: "Reconnecting…",
    restartHint: "The box is down while it restarts.",
    newSize: "New size",
    sizeOption: "{size} · {vcpu} vCPU · {memory} · {price}/mo",
    reviewResize: "Review resize…",
    noOtherSize: "No other size is available for this box.",
    cannotSet: "This interface cannot set this action's parameters yet.",
    returnWhenUp: "Actions return when the box is up.",
    noActions: "No actions are available on this box.",
    lockedGlyph: "⋯ ",
    moreLocked: "More actions locked",
    actionsNotLoaded: "Could not load the actions for this box.",
    rulesNoneBefore: "No ",
    rulesNoneTerm: "alert rules",
    rulesNoneAfter: " on this box.",
    rules: "Alert rules on this box: {n}",
    rulesFiring: " · ▲ {n} firing",
    rulesAcknowledged: " · △ {n} acknowledged",
    newRuleOnBox: "New rule on this box",
    size: "Size",
    perMonth: "{amount}/mo",
    specSize: "Size",
    vcpu: "vCPU",
    memory: "Memory",
    disk: "Disk",
    gigabytes: "{n} GB",
    share: "Share of monthly cost",
    shareText: "{box} of {total} a month",
    cpuHistory: "CPU utilisation",
    cpuHistorySubject: "CPU utilisation",
    memHistory: "Memory utilisation",
    memHistorySubject: "memory utilisation",
  },

  // The resize confirmation (screens/box-details, Resize Confirmation).
  resize: {
    now: "Now",
    newSize: "New size",
    monthlyPrice: "Monthly price",
    downtime:
      "The box will be down while it restarts at its new size. It is billed at the new size from now.",
    cancel: "Cancel",
    resize: "Resize",
    alertTag: "▲ ALERT",
    observed: "observed {value}",
    fired: "fired {time}",
    holds: "‖ Holds speed at x1",
    acknowledge: "Acknowledge",
    acknowledgeLabel: "Acknowledge {rule}",
    moreFiring: "+{n} more firing",
  },

  // An alert rule's condition in words (screens/alert-rules, Composing the
  // Condition): the Watch options and groups, the operators, and the
  // condition as a sentence's middle reads it.
  condition: {
    option: {
      cpu: "{box}: CPU",
      mem: "{box}: memory",
      customers: "Customers, all segments",
      segment: "Customers: {segment}",
      mrr: "MRR",
      cash: "Cash",
      unbilled: "Unbilled hosting",
    },
    group: { customers: "Customers", money: "Money", other: "Other" },
    ops: {
      ">": "is above",
      ">=": "is at or above",
      "<": "is below",
      "<=": "is at or below",
      "=nodata": "has no data",
    },
    metric: { cpu: "{box} CPU", mem: "{box} memory" },
    money: { mrr: "MRR", cash: "cash", unbilled: "unbilled hosting" },
    compare: {
      ">": "{subject} is above {value}",
      ">=": "{subject} is at or above {value}",
      "<": "{subject} is below {value}",
      "<=": "{subject} is at or below {value}",
    },
    noData: "{subject} has no data",
    percentValue: "{value}%",
    customers: {
      ">": "there are more than {value} customers",
      ">=": "there are at least {value} customers",
      "<": "there are fewer than {value} customers",
      "<=": "there are at most {value} customers",
    },
    inSegment: "{words} in {segment}",
  },

  // The Alerts tab (screens/alert-rules): the rules, the new rule form and
  // the alert log.
  alerts: {
    viewLabel: "Alerts view",
    viewRules: "Rules",
    viewLog: "Log",
    rulesHeading: "Alert rules",
    count: "{n} of {limit}",
    countLabel: "{n} of {limit} alert rules set",
    countLoading: "…",
    newRule: "New rule",
    limitNote: "{limit} of {limit} rules: delete one to set another.",
    reconnecting: "Reconnecting…",
    keyBefore: "An ",
    keyAlert: "alert",
    keyIs: " is ● ",
    keyResolved: "resolved",
    keyFiringBefore: ", ▲ ",
    keyFiring: "firing",
    keyAcknowledgedBefore: ", or △ firing and ",
    keyAcknowledged: "acknowledged",
    keyAfter: ".",
    formTitle: "New alert rule",
    watch: "Watch",
    condition: "Condition",
    value: "Value",
    ruleId: "Rule id",
    choose: "Choose…",
    unitCustomers: "customers",
    hintPercent: "A whole number of percent, as the gauges show it.",
    hintCustomers: "A whole number of customers.",
    hintMoney: "An amount, such as 100.00.",
    ruleIdHint:
      "Lowercase letters, digits and hyphens, starting with a letter. Proposed from the condition; you may change it.",
    sentence: "Fires when {words}.",
    sentenceChoose: "Choose what to watch and a condition.",
    sentenceValue: "Enter a value to complete the condition.",
    raw: "Condition: {condition}",
    now: "Now: {value}",
    setRule: "Set rule",
    cancel: "Cancel",
    chooseWatch: "Choose what to watch.",
    chooseCondition: "Choose a condition.",
    enterValue: "Enter a value.",
    enterRuleId: "Enter a rule id.",
    notSent: "Not sent: the connection dropped. Try again.",
    chipResolved: "● RESOLVED",
    chipFiring: "▲ FIRING",
    chipAcknowledged: "△ FIRING · ACKNOWLEDGED",
    observed: "Observed {value} · since {time}",
    lastKnown: "last known · ",
    holdsGlyph: "‖ ",
    holds: "Holds",
    holdsAfter: " speed at x1",
    acknowledge: "Acknowledge",
    acknowledgeLabel: "Acknowledge {rule}",
    delete: "Delete",
    deleteLabel: "Delete {rule}",
    confirmFiring: "Delete rule {rule}? Its alert resolves and stops holding the speed.",
    confirmAcknowledged: "Delete rule {rule}? Its alert resolves.",
    confirmResolved: "Delete rule {rule}?",
    ruleSet: "Rule {rule} set.",
    acknowledged: "Alert {rule} acknowledged.",
    deleted: "Rule {rule} deleted.",
    empty:
      "No alert rules yet. Set one to be woken when something changes: when its alert fires, the speed drops to x1 and is held there until you acknowledge the alert, delete its rule, or it resolves.",
    emptyWatching: "No alert rules in this game yet.",
    emptyEnded: "No alert rules were set in this game.",
    rulesNotLoaded: "The alert rules could not be loaded.",
    logHeading: "Alert log",
    logTime: "Time (UTC)",
    logRule: "Rule",
    logChange: "Change",
    logObserved: "Observed",
    changes: {
      firing: "▲ fired",
      resolved: "● resolved",
      acknowledged: "△ acknowledged",
      deleted: "rule deleted",
    } as Readonly<Record<string, string>>,
    showMore: "Show {n} more",
    logEmpty:
      "No alert changes yet. Every firing, resolution, acknowledgement and deleted rule is listed here, newest first.",
    logNotLoaded: "The alert log could not be loaded.",
  },

  // The alert strip (screens/game, Alert Strip).
  strip: {
    label: "Firing alerts",
    tag: "▲ ALERT",
    raw: " ({condition})",
    observed: "observed {value}",
    fired: "fired {time}",
    holdsGlyph: "‖ ",
    holds: "Holds",
    holdsAfter: " speed at x1",
    acknowledge: "Acknowledge",
    acknowledgeLabel: "Acknowledge {rule}",
    rules: "Rules",
    rulesLabel: "Rules for {rule}",
    moreFiring: "+{n} more firing",
    announce: "Alert {rule} firing: {words}. The speed is held at x1.",
  },

  // Every refusal in words, by code (flows/connection, Refusals in Words).
  refusals: {
    actionUnavailable: "This action is not available now.",
    invalidParamsUntil: "The game is already past this instant. Choose a later one.",
    invalidParamsRule: "The server did not accept this rule id: {message}",
    invalidParamsScenario: "This scenario is no longer on the server.",
    invalidParamsSettings: "The server did not accept these settings: {message}",
    alreadyPendingBox:
      "Another action on {box} was accepted in this same game second. Wait for it to show, then try again if you still need to.",
    alreadyPendingRule:
      "Another change to rule {rule} was accepted in this same game second. Wait for it to show, then try again if you still need to.",
    tooLarge: "The request was too large for the server to read.",
    invalidRequest:
      "The server could not read the request. This is a fault in the interface; please report it with this message: {message}",
    speedHeld: "The speed is held at x1 by a firing alert.",
    invalidSpeed: "The server did not accept this speed: {message}",
    notJoined: "Nobody is playing this game now, so it cannot be changed.",
    alreadyJoined: "Someone else is already playing this game.",
    joinedFirst: "Someone else joined this game first. You are watching it.",
    gameEnded: "This game has ended.",
    invalidCondition: "The server could not read this condition: {message}",
    unknownObservable: "This game does not show {observable}, so a rule cannot watch it.",
    ruleExists:
      "A rule called {rule} already exists. Choose another id, or delete that rule first.",
    tooManyRules:
      "This game already has {limit} rules, the most it can hold. Delete one to set another.",
    noSuchRule: "Rule {rule} no longer exists.",
    notFiring: "This alert is no longer firing, or was already acknowledged.",
    noSuchGame: "There is no game {game} on this server. It may have been deleted.",
    scenarioNotLoaded:
      "This scenario could not be loaded on the server. Its error is on the server's console.",
    shuttingDown: "The server is shutting down. Start it again, then reload this page.",
    unknown: "The server refused this: {message}",
    unknownCode: "(code: {code})",
  },
} as const;

/** The values a message's placeholders take, by name. */
export type MessageValues = Readonly<Record<string, string | number>>;

/**
 * Fills a message's {name} placeholders with values, in one pass: a value
 * is never read again for placeholders, and a placeholder with no value is
 * left as it is. The result is text, to be shown by text interpolation.
 */
export function fill(template: string, values: MessageValues): string {
  return template.replace(/\{([A-Za-z]+)\}/g, (whole, name: string) => {
    const value = values[name];
    return value === undefined ? whole : String(value);
  });
}
