export namespace config {
	
	export class ThemeConfig {
	    mode: string;
	    accent_hex: string;
	    glass_opacity: number;
	    glass_tint: number;
	    glass_blur: number;
	    glass_style: string;
	    anim_speed: number;
	    hide_from_taskbar: boolean;
	    preset: string;
	
	    static createFrom(source: any = {}) {
	        return new ThemeConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.accent_hex = source["accent_hex"];
	        this.glass_opacity = source["glass_opacity"];
	        this.glass_tint = source["glass_tint"];
	        this.glass_blur = source["glass_blur"];
	        this.glass_style = source["glass_style"];
	        this.anim_speed = source["anim_speed"];
	        this.hide_from_taskbar = source["hide_from_taskbar"];
	        this.preset = source["preset"];
	    }
	}
	export class ValorantServer {
	    id: string;
	    name: string;
	    region: string;
	    host: string;
	    tcp_port: number;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new ValorantServer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.region = source["region"];
	        this.host = source["host"];
	        this.tcp_port = source["tcp_port"];
	        this.note = source["note"];
	    }
	}
	export class ServiceProbe {
	    id: string;
	    name: string;
	    urls: string[];
	    require_tls13?: boolean;
	    core?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ServiceProbe(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.urls = source["urls"];
	        this.require_tls13 = source["require_tls13"];
	        this.core = source["core"];
	    }
	}
	export class Config {
	    zapret_dir: string;
	    last_strategy: string;
	    auto_start: boolean;
	    autostart_mode: string;
	    game_filter: string;
	    custom_domains: string[];
	    stun_servers: string[];
	    general_ping_host: string;
	    services: ServiceProbe[];
	    valorant_servers: ValorantServer[];
	    theme: ThemeConfig;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.zapret_dir = source["zapret_dir"];
	        this.last_strategy = source["last_strategy"];
	        this.auto_start = source["auto_start"];
	        this.autostart_mode = source["autostart_mode"];
	        this.game_filter = source["game_filter"];
	        this.custom_domains = source["custom_domains"];
	        this.stun_servers = source["stun_servers"];
	        this.general_ping_host = source["general_ping_host"];
	        this.services = this.convertValues(source["services"], ServiceProbe);
	        this.valorant_servers = this.convertValues(source["valorant_servers"], ValorantServer);
	        this.theme = this.convertValues(source["theme"], ThemeConfig);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	

}

export namespace desktopwatch {
	
	export class WindowLayout {
	    x: number;
	    y: number;
	    width: number;
	    height: number;
	    monitor_width: number;
	    monitor_height: number;
	    scale: number;
	
	    static createFrom(source: any = {}) {
	        return new WindowLayout(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.x = source["x"];
	        this.y = source["y"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.monitor_width = source["monitor_width"];
	        this.monitor_height = source["monitor_height"];
	        this.scale = source["scale"];
	    }
	}

}

export namespace main {
	
	export class ValorantSnapshot {
	    valorant: netcheck.ValorantResult[];
	    general: netcheck.PingStats;
	
	    static createFrom(source: any = {}) {
	        return new ValorantSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.valorant = this.convertValues(source["valorant"], netcheck.ValorantResult);
	        this.general = this.convertValues(source["general"], netcheck.PingStats);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace netcheck {
	
	export class EndpointResult {
	    url: string;
	    ok: boolean;
	    rtt_ms: number;
	    latency_ms: number;
	    status?: number;
	    tls_version?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new EndpointResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.ok = source["ok"];
	        this.rtt_ms = source["rtt_ms"];
	        this.latency_ms = source["latency_ms"];
	        this.status = source["status"];
	        this.tls_version = source["tls_version"];
	        this.error = source["error"];
	    }
	}
	export class HistoryEntry {
	    timestamp: number;
	    score: number;
	    max_score: number;
	    avg_ping_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoryEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.score = source["score"];
	        this.max_score = source["max_score"];
	        this.avg_ping_ms = source["avg_ping_ms"];
	    }
	}
	export class PingStats {
	    host: string;
	    ip?: string;
	    method: string;
	    sent: number;
	    received: number;
	    loss_pct: number;
	    avg_ms: number;
	    min_ms: number;
	    max_ms: number;
	    jitter_ms: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new PingStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.host = source["host"];
	        this.ip = source["ip"];
	        this.method = source["method"];
	        this.sent = source["sent"];
	        this.received = source["received"];
	        this.loss_pct = source["loss_pct"];
	        this.avg_ms = source["avg_ms"];
	        this.min_ms = source["min_ms"];
	        this.max_ms = source["max_ms"];
	        this.jitter_ms = source["jitter_ms"];
	        this.error = source["error"];
	    }
	}
	export class ValorantResult {
	    id: string;
	    name: string;
	    region: string;
	    host: string;
	    stats: PingStats;
	
	    static createFrom(source: any = {}) {
	        return new ValorantResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.region = source["region"];
	        this.host = source["host"];
	        this.stats = this.convertValues(source["stats"], PingStats);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ServiceResult {
	    id: string;
	    name: string;
	    ok: boolean;
	    rtt_ms: number;
	    latency_ms: number;
	    endpoints?: EndpointResult[];
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new ServiceResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.ok = source["ok"];
	        this.rtt_ms = source["rtt_ms"];
	        this.latency_ms = source["latency_ms"];
	        this.endpoints = this.convertValues(source["endpoints"], EndpointResult);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Report {
	    timestamp: number;
	    timestamp_text: string;
	    strategy: string;
	    youtube: ServiceResult;
	    discord_web: ServiceResult;
	    discord_voice: ServiceResult;
	    riot_auth: ServiceResult;
	    services?: ServiceResult[];
	    valorant: ValorantResult[];
	    general: PingStats;
	    custom?: ServiceResult[];
	    score: number;
	    max_score: number;
	    avg_ping_ms: number;
	    valorant_avg_loss: number;
	    best_valorant?: string;
	
	    static createFrom(source: any = {}) {
	        return new Report(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.timestamp_text = source["timestamp_text"];
	        this.strategy = source["strategy"];
	        this.youtube = this.convertValues(source["youtube"], ServiceResult);
	        this.discord_web = this.convertValues(source["discord_web"], ServiceResult);
	        this.discord_voice = this.convertValues(source["discord_voice"], ServiceResult);
	        this.riot_auth = this.convertValues(source["riot_auth"], ServiceResult);
	        this.services = this.convertValues(source["services"], ServiceResult);
	        this.valorant = this.convertValues(source["valorant"], ValorantResult);
	        this.general = this.convertValues(source["general"], PingStats);
	        this.custom = this.convertValues(source["custom"], ServiceResult);
	        this.score = source["score"];
	        this.max_score = source["max_score"];
	        this.avg_ping_ms = source["avg_ping_ms"];
	        this.valorant_avg_loss = source["valorant_avg_loss"];
	        this.best_valorant = source["best_valorant"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Progress {
	    running: boolean;
	    index: number;
	    total: number;
	    file_name: string;
	    phase: string;
	    error?: string;
	    result?: Report;
	
	    static createFrom(source: any = {}) {
	        return new Progress(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.index = source["index"];
	        this.total = source["total"];
	        this.file_name = source["file_name"];
	        this.phase = source["phase"];
	        this.error = source["error"];
	        this.result = this.convertValues(source["result"], Report);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class StrategyResult {
	    file_name: string;
	    name: string;
	    last_run: number;
	    last_run_text: string;
	    report: Report;
	    history: HistoryEntry[];
	
	    static createFrom(source: any = {}) {
	        return new StrategyResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file_name = source["file_name"];
	        this.name = source["name"];
	        this.last_run = source["last_run"];
	        this.last_run_text = source["last_run_text"];
	        this.report = this.convertValues(source["report"], Report);
	        this.history = this.convertValues(source["history"], HistoryEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ResultsFile {
	    updated_at: number;
	    last_benchmark?: number;
	    last_benchmark_text?: string;
	    best_strategy?: string;
	    strategies: Record<string, StrategyResult>;
	
	    static createFrom(source: any = {}) {
	        return new ResultsFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.updated_at = source["updated_at"];
	        this.last_benchmark = source["last_benchmark"];
	        this.last_benchmark_text = source["last_benchmark_text"];
	        this.best_strategy = source["best_strategy"];
	        this.strategies = this.convertValues(source["strategies"], StrategyResult, true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class StressServerMetrics {
	    id: string;
	    name: string;
	    region: string;
	    host: string;
	    sent: number;
	    lost: number;
	    lossPct: number;
	    currentMs: number;
	    minMs: number;
	    avgMs: number;
	    maxMs: number;
	    jitterMs: number;
	    spikes: number;
	    history: number[];
	    verdict: string;
	    verdictCode: string;
	
	    static createFrom(source: any = {}) {
	        return new StressServerMetrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.region = source["region"];
	        this.host = source["host"];
	        this.sent = source["sent"];
	        this.lost = source["lost"];
	        this.lossPct = source["lossPct"];
	        this.currentMs = source["currentMs"];
	        this.minMs = source["minMs"];
	        this.avgMs = source["avgMs"];
	        this.maxMs = source["maxMs"];
	        this.jitterMs = source["jitterMs"];
	        this.spikes = source["spikes"];
	        this.history = source["history"];
	        this.verdict = source["verdict"];
	        this.verdictCode = source["verdictCode"];
	    }
	}
	export class StressSnapshot {
	    running: boolean;
	    elapsedSec: number;
	    totalSec: number;
	    strategyLabel: string;
	    zapretActive: boolean;
	    servers: StressServerMetrics[];
	
	    static createFrom(source: any = {}) {
	        return new StressSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.elapsedSec = source["elapsedSec"];
	        this.totalSec = source["totalSec"];
	        this.strategyLabel = source["strategyLabel"];
	        this.zapretActive = source["zapretActive"];
	        this.servers = this.convertValues(source["servers"], StressServerMetrics);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace runner {
	
	export class WinDivertStatus {
	    installed: boolean;
	    running: boolean;
	    service_name: string;
	    state: string;
	
	    static createFrom(source: any = {}) {
	        return new WinDivertStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.installed = source["installed"];
	        this.running = source["running"];
	        this.service_name = source["service_name"];
	        this.state = source["state"];
	    }
	}
	export class Status {
	    running: boolean;
	    strategy_name: string;
	    file_name: string;
	    binary_name: string;
	    pid: number;
	    started_at: number;
	    uptime_sec: number;
	    win_divert: WinDivertStatus;
	    last_error?: string;
	    logs?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.strategy_name = source["strategy_name"];
	        this.file_name = source["file_name"];
	        this.binary_name = source["binary_name"];
	        this.pid = source["pid"];
	        this.started_at = source["started_at"];
	        this.uptime_sec = source["uptime_sec"];
	        this.win_divert = this.convertValues(source["win_divert"], WinDivertStatus);
	        this.last_error = source["last_error"];
	        this.logs = source["logs"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Strategy {
	    name: string;
	    file_name: string;
	    file_path: string;
	    winws_path: string;
	    binary_name: string;
	    work_dir: string;
	    args: string[];
	    raw_command: string;
	    full_command: string;
	    valid: boolean;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new Strategy(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.file_name = source["file_name"];
	        this.file_path = source["file_path"];
	        this.winws_path = source["winws_path"];
	        this.binary_name = source["binary_name"];
	        this.work_dir = source["work_dir"];
	        this.args = source["args"];
	        this.raw_command = source["raw_command"];
	        this.full_command = source["full_command"];
	        this.valid = source["valid"];
	        this.error = source["error"];
	    }
	}
	export class TweaksStatus {
	    spotify_fix: boolean;
	    game_filter: boolean;
	    list_path: string;
	    filter_path: string;
	
	    static createFrom(source: any = {}) {
	        return new TweaksStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.spotify_fix = source["spotify_fix"];
	        this.game_filter = source["game_filter"];
	        this.list_path = source["list_path"];
	        this.filter_path = source["filter_path"];
	    }
	}

}

export namespace theme {
	
	export class Info {
	    mode: string;
	    source: string;
	    accent_hex: string;
	    accent_rgb: string;
	    wallpaper_path?: string;
	    glass_opacity: number;
	    glass_tint: number;
	    glass_blur: number;
	    glass_style: string;
	    anim_speed: number;
	    hide_from_taskbar: boolean;
	    preset?: string;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.source = source["source"];
	        this.accent_hex = source["accent_hex"];
	        this.accent_rgb = source["accent_rgb"];
	        this.wallpaper_path = source["wallpaper_path"];
	        this.glass_opacity = source["glass_opacity"];
	        this.glass_tint = source["glass_tint"];
	        this.glass_blur = source["glass_blur"];
	        this.glass_style = source["glass_style"];
	        this.anim_speed = source["anim_speed"];
	        this.hide_from_taskbar = source["hide_from_taskbar"];
	        this.preset = source["preset"];
	    }
	}

}

