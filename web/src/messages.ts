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

  // Skeleton frames' late line (ui_common.css 2, .loading-line).
  loading: "Loading…",
  tryAgain: "Try again",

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
    moreSpells: "And {n} earlier no-data spells.",
    moreSpell: "And 1 earlier no-data spell.",
    notCurrent: "Not current: reconnecting.",
    loading: "Loading…",
    error: "Could not load the {subject} history.",
    tryAgain: "Try again",
    reconnecting: "Reconnecting…",
    empty: "No history yet: the first minute is recorded at {time}.",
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
