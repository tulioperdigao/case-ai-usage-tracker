import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { CurrencyPipe, DatePipe } from '@angular/common';
import { forkJoin } from 'rxjs';

import { UsageService } from '../../services/usage.service';
import type { Summary } from '../../models/summary';
import type { ConsumptionEvent, Tool } from '../../models/event';

@Component({
  selector: 'app-dashboard',
  imports: [FormsModule, CurrencyPipe, DatePipe],
  templateUrl: './dashboard.html',
  styleUrl: './dashboard.css'
})
export class Dashboard {
  private readonly usageService = inject(UsageService);

  developerId = 'dev-123';
  month = new Date().toISOString().slice(0, 7);

  summary = signal<Summary | null>(null);
  events = signal<ConsumptionEvent[]>([]);
  loading = signal(false);
  error = signal('');

  readonly tools: Tool[] = ['devin', 'copilot', 'bedrock'];

  readonly toolNames: Record<Tool, string> = {
    devin: 'Devin',
    copilot: 'GitHub Copilot',
    bedrock: 'Amazon Bedrock'
  };

  readonly toolUnits: Record<Tool, string> = {
    devin: 'ACUs',
    copilot: 'Requisições',
    bedrock: 'Tokens'
  };

  search(): void {
    if (!this.developerId.trim() || !this.month || this.loading()) {
      return;
    }

    this.loading.set(true);
    this.error.set('');
    this.summary.set(null);
    this.events.set([]);

    forkJoin({
      summary: this.usageService.getSummary(
        this.developerId.trim(),
        this.month
      ),
      events: this.usageService.getEvents(
        this.developerId.trim()
      )
    }).subscribe({
      next: (response) => {
        this.summary.set(response.summary);
        this.events.set(response.events.items);
        this.loading.set(false);
      },
      error: (err) => {
        this.error.set(
          err.status === 404
            ? 'Nenhum registro encontrado para este desenvolvedor.'
            : 'Não foi possível consultar o consumo.'
        );

        this.loading.set(false);
      }
    });
  }
}
