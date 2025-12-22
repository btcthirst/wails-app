import { Component, OnInit, ChangeDetectorRef } from '@angular/core';
import { GetStats } from '../../../wailsjs/go/service/DashboardService';
import { OpenAndReadXLSX } from '../../../wailsjs/go/service/ImportService';
import { service } from '../../../wailsjs/go/models';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'app-dashboard',
  imports: [CommonModule],
  templateUrl: './dashboard.html',
  styleUrl: './dashboard.css',
})
export class Dashboard implements OnInit {
  stats: service.DashboardStats | null = null;
  loading = true;
  error: string | null = null;

  xlsxData: service.XLSXData | null = null;
  xlsxLoading = false;
  xlsxError: string | null = null;
  selectedSheetIndex = 0;

  constructor(private cdr: ChangeDetectorRef) { }

  ngOnInit(): void {
    this.loadStats();
  }

  async loadStats(): Promise<void> {
    try {
      this.loading = true;
      this.error = null;
      const result = await GetStats();

      this.stats = result;
      this.loading = false;
      this.cdr.detectChanges();
    } catch (err) {
      console.error('Error loading stats:', err);
      this.error = err instanceof Error ? err.message : 'Failed to load stats';
      this.loading = false;
      this.cdr.detectChanges();
    }
  }

  async importXLSX(): Promise<void> {
    try {
      this.xlsxLoading = true;
      this.xlsxError = null;
      this.cdr.detectChanges();

      const result = await OpenAndReadXLSX();

      this.xlsxData = result;
      this.xlsxLoading = false;
      this.cdr.detectChanges();
    } catch (err) {
      console.error('Error importing XLSX:', err);
      this.xlsxError = err instanceof Error ? err.message : 'Failed to load XLSX';
      this.xlsxLoading = false;
      this.cdr.detectChanges();
    }
  }
}
