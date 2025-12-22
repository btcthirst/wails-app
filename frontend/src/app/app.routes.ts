import { Routes } from '@angular/router';
import { Dashboard } from './dashboard/dashboard';
import { Imports } from './imports/imports';
import { Apartments } from './apartments/apartments';
import { Owners } from './owners/owners';
import { Settings } from './settings/settings';

export const routes: Routes = [
    { path: '', redirectTo: '/dashboard', pathMatch: 'full' },
    { path: 'dashboard', component: Dashboard },
    { path: 'imports', component: Imports },
    { path: 'apartments', component: Apartments },
    { path: 'owners', component: Owners },
    { path: 'settings', component: Settings },
];
