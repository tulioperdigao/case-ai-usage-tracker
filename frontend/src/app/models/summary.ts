import type { Tool } from './event';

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
  by_tool: Partial<Record<Tool, ToolSummary>>;
  last_activity: string | null;
}
