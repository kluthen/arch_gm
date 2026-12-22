// Server unreachable on the pages outside the game (flows/connection,
// Server Unreachable; flows/home-to-game, Refusals and an Unreachable
// Server): once a request gets no answer at all, the page's attempt runs on
// the connection flow's schedule, counting down to the next one, until the
// server answers again; Retry now runs one at once. The page decides what
// an attempt reads and what it reads again once the server is back.
import { reactive, readonly } from "vue";
import { reconnectDelay } from "./api/stream";

export interface WatchState {
  /** Whether the server is unreachable: the banner shows. */
  down: boolean;
  /** Whether an attempt is running. */
  trying: boolean;
  /** Whole seconds to the next scheduled attempt. */
  secondsLeft: number;
}

/**
 * ServerWatch runs a page's attempts while the server is unreachable. An
 * attempt resolves true when the server answered, whatever it answered.
 */
export class ServerWatch {
  private readonly model = reactive<WatchState>({ down: false, trying: false, secondsLeft: 0 });
  readonly state = readonly(this.model);
  private failures = 0;
  private due = 0;
  private timer: ReturnType<typeof setTimeout> | undefined;
  private ticker: ReturnType<typeof setInterval> | undefined;

  constructor(
    private readonly attempt: () => Promise<boolean>,
    private readonly back: () => void,
  ) {}

  /** A request got no answer: the banner shows and the schedule starts. */
  // @spec-link [[rule_ui_shows_connection_loss]]
  lost(): void {
    if (this.model.down) return;
    this.model.down = true;
    // The request that got no answer was the first attempt.
    this.failures = 1;
    this.schedule();
  }

  /** Retry now: an attempt at once; if it fails, the countdown restarts at the current step. */
  retryNow(): void {
    if (!this.model.down || this.model.trying) return;
    void this.run(false);
  }

  /** Stops the schedule, when the page goes. */
  stop(): void {
    this.clear();
    this.model.down = false;
    this.model.trying = false;
  }

  private clear(): void {
    clearTimeout(this.timer);
    clearInterval(this.ticker);
    this.timer = undefined;
    this.ticker = undefined;
  }

  // @spec-link [[rule_ui_shows_connection_loss]]
  private schedule(): void {
    this.clear();
    const wait = reconnectDelay(this.failures);
    this.due = Date.now() + wait;
    this.count();
    this.ticker = setInterval(() => this.count(), 1000);
    this.timer = setTimeout(() => void this.run(true), wait);
  }

  private count(): void {
    this.model.secondsLeft = Math.max(0, Math.ceil((this.due - Date.now()) / 1000));
  }

  // @spec-link [[rule_ui_shows_connection_loss]]
  private async run(scheduled: boolean): Promise<void> {
    this.clear();
    this.model.trying = true;
    const answered = await this.attempt();
    this.model.trying = false;
    if (!this.model.down) return; // stopped meanwhile
    if (answered) {
      this.model.down = false;
      this.failures = 0;
      this.back();
      return;
    }
    if (scheduled) this.failures++;
    this.schedule();
  }
}
