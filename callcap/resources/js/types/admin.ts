export interface Operator {
    id: string;
    role: 'admin' | 'reader';
}

export interface SharedProps {
    name: string;
    status: string | null;
    operator: Operator | null;
    [key: string]: unknown;
}

export interface Balance {
    tenant_id: string;
    period: string;
    cap: number;
    held: number;
    spent: number;
    available: number;
}

export interface PolicyChange {
    actor: string;
    kind: string;
    target: string;
    previous: string;
    next: string;
    created_at: string;
}

export interface Agent {
    agent_id: string;
    tenant_id: string;
    granted: boolean;
}

export interface ExecutionRow {
    id: string;
    tenant_id: string;
    agent_id: string;
    period: string;
    status: string;
    price: number;
    created_at: string;
    lookup_error: string | null;
}

export interface Movement {
    event: string;
    held_delta: number;
    spent_delta: number;
    created_at: string;
}

export interface ExecutionDetail extends ExecutionRow {
    tool: string;
    reason: string;
    ledger: Movement[];
}

export interface PageLink {
    url: string | null;
    label: string;
    active: boolean;
}

export interface Paginator<T> {
    data: T[];
    links: PageLink[];
    total: number;
    from: number | null;
    to: number | null;
}

export function money(cents: number): string {
    return `$${(cents / 100).toFixed(2)}`;
}

export function utc(value: string): string {
    return new Date(value)
        .toISOString()
        .replace('T', ' ')
        .replace(/\.\d+Z$/, ' UTC');
}
