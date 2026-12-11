package commands

import laravel "go.laravel.com"

// All lists the app's own console commands.
var All = []laravel.Command{&Backup{}, &PaydayEmails{}, &SyncBanks{}, &RefreshRates{}, &ImportOldApp{}}
