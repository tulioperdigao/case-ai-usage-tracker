export type Tool = 'devin' | 'copilot' | 'bedrock';

export interface ConsumptionEvent {
  event_id: string;
  developer_id: string;
  tool: Tool;
  quantity: number;
  cost_usd: number;
  timestamp: string;
}

export interface EventsResponse {
  items: ConsumptionEvent[];
}
