export type Tool = 'devin' | 'copilot' | 'bedrock';

export interface ToolSummary {
  quantity: number;
  cost_usd: number;
  events: number;
}

export interface Summary {
  developer_id: string;
  month: string;
  total_cost_usd: number;
  total_events: number;
  by_tool: Record<Tool, ToolSummary>;
  last_activity: string | null;
}

export interface UsageEvent {
  event_id: string;
  tool: Tool;
  quantity: number;
  cost_usd: number;
  timestamp: string;
}

export interface DayActivity {
  date: string;
  events: number;
  cost_usd: number;
}

export interface Activity {
  developer_id: string;
  year: string;
  days: DayActivity[];
}

export interface EventList {
  items: UsageEvent[];
  next_token?: string;
}
