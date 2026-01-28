// Copyright (c) 2024 Nutanix Inc. All rights reserved.
// Access Pulse - Web Dashboard

package api

// DashboardHTML contains the embedded HTML dashboard
const DashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Access Pulse - IAM Analysis Dashboard</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <style>
        .gradient-bg { background: linear-gradient(135deg, #1e3a5f 0%, #0f172a 100%); }
        .card { background: rgba(255, 255, 255, 0.05); backdrop-filter: blur(10px); border: 1px solid rgba(255,255,255,0.1); }
        .risk-critical { background: linear-gradient(135deg, #dc2626 0%, #991b1b 100%); }
        .risk-high { background: linear-gradient(135deg, #ea580c 0%, #c2410c 100%); }
        .risk-medium { background: linear-gradient(135deg, #d97706 0%, #b45309 100%); }
        .risk-low { background: linear-gradient(135deg, #16a34a 0%, #15803d 100%); }
        .loading { display: flex; justify-content: center; align-items: center; min-height: 200px; }
        .spinner { border: 4px solid rgba(255,255,255,0.1); border-left: 4px solid #3b82f6; border-radius: 50%; width: 40px; height: 40px; animation: spin 1s linear infinite; }
        @keyframes spin { 0% { transform: rotate(0deg); } 100% { transform: rotate(360deg); } }
    </style>
</head>
<body class="gradient-bg min-h-screen text-white">
    <header class="border-b border-white/10 px-6 py-4">
        <div class="max-w-7xl mx-auto flex items-center justify-between">
            <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-lg bg-blue-500 flex items-center justify-center">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
                    </svg>
                </div>
                <div>
                    <h1 class="text-xl font-bold">Access Pulse</h1>
                    <p class="text-sm text-gray-400">IAM Analysis Dashboard</p>
                </div>
            </div>
            <div class="flex items-center gap-4">
                <span id="lastUpdated" class="text-sm text-gray-400"></span>
                <button onclick="refreshData()" class="px-4 py-2 bg-blue-500 hover:bg-blue-600 rounded-lg transition flex items-center gap-2">
                    <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                    </svg>
                    Refresh
                </button>
            </div>
        </div>
    </header>

    <main class="max-w-7xl mx-auto px-6 py-8">
        <div id="loadingState" class="loading"><div class="spinner"></div></div>

        <div id="dashboardContent" class="hidden">
            <div class="card rounded-xl p-6 mb-8">
                <div class="flex items-center justify-between">
                    <div>
                        <h2 class="text-lg text-gray-400 mb-1">Overall Compliance Score</h2>
                        <div class="flex items-baseline gap-3">
                            <span id="complianceScore" class="text-5xl font-bold">--</span>
                            <span class="text-2xl text-gray-400">/ 100</span>
                        </div>
                    </div>
                    <div class="text-right">
                        <p class="text-gray-400">Average Risk Score</p>
                        <span id="avgRiskScore" class="text-2xl font-semibold">--</span>
                    </div>
                </div>
            </div>

            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
                <div class="card rounded-xl p-6">
                    <div class="flex items-center justify-between mb-4">
                        <span class="text-gray-400">Total Users</span>
                        <div class="w-10 h-10 rounded-lg bg-blue-500/20 flex items-center justify-center">
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-blue-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197m13.5-9a2.5 2.5 0 11-5 0 2.5 2.5 0 015 0z" />
                            </svg>
                        </div>
                    </div>
                    <span id="totalUsers" class="text-3xl font-bold">--</span>
                </div>

                <div class="card rounded-xl p-6 border-l-4 border-red-500">
                    <div class="flex items-center justify-between mb-4">
                        <span class="text-gray-400">Dormant Accounts</span>
                        <div class="w-10 h-10 rounded-lg bg-red-500/20 flex items-center justify-center">
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-red-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                            </svg>
                        </div>
                    </div>
                    <span id="dormantCount" class="text-3xl font-bold text-red-400">--</span>
                    <p class="text-xs text-gray-500 mt-1">Inactive 90+ days</p>
                </div>

                <div class="card rounded-xl p-6 border-l-4 border-orange-500">
                    <div class="flex items-center justify-between mb-4">
                        <span class="text-gray-400">Shadow Admins</span>
                        <div class="w-10 h-10 rounded-lg bg-orange-500/20 flex items-center justify-center">
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-orange-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
                            </svg>
                        </div>
                    </div>
                    <span id="shadowAdminCount" class="text-3xl font-bold text-orange-400">--</span>
                    <p class="text-xs text-gray-500 mt-1">Users with admin access</p>
                </div>

                <div class="card rounded-xl p-6 border-l-4 border-yellow-500">
                    <div class="flex items-center justify-between mb-4">
                        <span class="text-gray-400">Over-Privileged</span>
                        <div class="w-10 h-10 rounded-lg bg-yellow-500/20 flex items-center justify-center">
                            <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-yellow-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
                            </svg>
                        </div>
                    </div>
                    <span id="overPrivilegedCount" class="text-3xl font-bold text-yellow-400">--</span>
                    <p class="text-xs text-gray-500 mt-1">Excessive permissions</p>
                </div>
            </div>

            <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
                <div class="card rounded-xl p-6">
                    <h3 class="text-lg font-semibold mb-4">Risk Distribution</h3>
                    <canvas id="riskChart"></canvas>
                </div>
                <div class="card rounded-xl p-6">
                    <h3 class="text-lg font-semibold mb-4">User Types</h3>
                    <canvas id="userTypeChart"></canvas>
                </div>
            </div>

            <div class="card rounded-xl p-6">
                <div class="flex items-center justify-between mb-4">
                    <h3 class="text-lg font-semibold">High Risk Users</h3>
                    <span id="highRiskBadge" class="px-3 py-1 bg-red-500/20 text-red-400 rounded-full text-sm">-- users</span>
                </div>
                <div class="overflow-x-auto">
                    <table class="w-full">
                        <thead>
                            <tr class="text-left text-gray-400 border-b border-white/10">
                                <th class="pb-3">User</th>
                                <th class="pb-3">Type</th>
                                <th class="pb-3">Risk Score</th>
                                <th class="pb-3">Days Inactive</th>
                                <th class="pb-3">Risk Factors</th>
                            </tr>
                        </thead>
                        <tbody id="highRiskTable"></tbody>
                    </table>
                </div>
            </div>
        </div>

        <div id="errorState" class="hidden card rounded-xl p-8 text-center">
            <svg xmlns="http://www.w3.org/2000/svg" class="h-16 w-16 mx-auto text-red-400 mb-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
            </svg>
            <h3 class="text-xl font-semibold mb-2">Analysis Failed</h3>
            <p id="errorMessage" class="text-gray-400 mb-4">Unable to fetch analysis data</p>
            <button onclick="refreshData()" class="px-4 py-2 bg-blue-500 hover:bg-blue-600 rounded-lg transition">Try Again</button>
        </div>
    </main>

    <script>
        let riskChart = null;
        let userTypeChart = null;

        async function fetchAnalysis() {
            const response = await fetch('/api/v1/analysis');
            if (!response.ok) throw new Error('Failed to fetch analysis');
            return response.json();
        }

        function showLoading() {
            document.getElementById('loadingState').classList.remove('hidden');
            document.getElementById('dashboardContent').classList.add('hidden');
            document.getElementById('errorState').classList.add('hidden');
        }

        function showError(message) {
            document.getElementById('loadingState').classList.add('hidden');
            document.getElementById('dashboardContent').classList.add('hidden');
            document.getElementById('errorState').classList.remove('hidden');
            document.getElementById('errorMessage').textContent = message;
        }

        function showDashboard() {
            document.getElementById('loadingState').classList.add('hidden');
            document.getElementById('dashboardContent').classList.remove('hidden');
            document.getElementById('errorState').classList.add('hidden');
        }

        function updateDashboard(data) {
            const summary = data.summary;
            document.getElementById('totalUsers').textContent = summary.total_users;
            document.getElementById('dormantCount').textContent = summary.dormant_account_count;
            document.getElementById('shadowAdminCount').textContent = summary.shadow_admin_count;
            document.getElementById('overPrivilegedCount').textContent = summary.over_privileged_count;
            document.getElementById('complianceScore').textContent = summary.compliance_score;
            document.getElementById('avgRiskScore').textContent = summary.average_risk_score.toFixed(1);
            document.getElementById('highRiskBadge').textContent = summary.high_risk_count + ' users';
            document.getElementById('lastUpdated').textContent = 'Updated: ' + new Date(data.generated_at).toLocaleTimeString();
            updateRiskChart(summary);
            updateUserTypeChart(data.all_user_profiles || []);
            updateHighRiskTable(data.high_risk_users || []);
        }

        function updateRiskChart(summary) {
            const ctx = document.getElementById('riskChart').getContext('2d');
            if (riskChart) riskChart.destroy();
            riskChart = new Chart(ctx, {
                type: 'doughnut',
                data: {
                    labels: ['High Risk', 'Medium Risk', 'Low Risk'],
                    datasets: [{
                        data: [summary.high_risk_count, summary.medium_risk_count, summary.low_risk_count],
                        backgroundColor: ['#ef4444', '#f59e0b', '#22c55e'],
                        borderWidth: 0
                    }]
                },
                options: {
                    responsive: true,
                    plugins: { legend: { position: 'bottom', labels: { color: '#9ca3af' } } }
                }
            });
        }

        function updateUserTypeChart(users) {
            const typeCounts = {};
            users.forEach(u => {
                const type = u.user.type || 'unknown';
                typeCounts[type] = (typeCounts[type] || 0) + 1;
            });
            const ctx = document.getElementById('userTypeChart').getContext('2d');
            if (userTypeChart) userTypeChart.destroy();
            userTypeChart = new Chart(ctx, {
                type: 'bar',
                data: {
                    labels: Object.keys(typeCounts),
                    datasets: [{ label: 'Users', data: Object.values(typeCounts), backgroundColor: '#3b82f6', borderRadius: 4 }]
                },
                options: {
                    responsive: true,
                    plugins: { legend: { display: false } },
                    scales: {
                        x: { ticks: { color: '#9ca3af' }, grid: { display: false } },
                        y: { ticks: { color: '#9ca3af' }, grid: { color: 'rgba(255,255,255,0.1)' } }
                    }
                }
            });
        }

        function updateHighRiskTable(users) {
            const tbody = document.getElementById('highRiskTable');
            tbody.innerHTML = '';
            if (users.length === 0) {
                tbody.innerHTML = '<tr><td colspan="5" class="py-8 text-center text-gray-400">No high-risk users found</td></tr>';
                return;
            }
            users.slice(0, 10).forEach(profile => {
                const row = document.createElement('tr');
                row.className = 'border-b border-white/5 hover:bg-white/5';
                const riskFactors = (profile.risk_factors || []).map(f => f.type.replace('_', ' ')).join(', ');
                row.innerHTML = '<td class="py-4"><div class="font-medium">' + profile.user.username + '</div><div class="text-sm text-gray-400">' + (profile.user.email || '-') + '</div></td>' +
                    '<td class="py-4"><span class="px-2 py-1 bg-blue-500/20 text-blue-400 rounded text-sm">' + profile.user.type + '</span></td>' +
                    '<td class="py-4"><div class="flex items-center gap-2"><div class="w-16 h-2 bg-gray-700 rounded-full overflow-hidden"><div class="h-full ' + (profile.risk_score >= 70 ? 'bg-red-500' : profile.risk_score >= 50 ? 'bg-orange-500' : 'bg-yellow-500') + '" style="width: ' + profile.risk_score + '%"></div></div><span class="font-medium">' + profile.risk_score + '</span></div></td>' +
                    '<td class="py-4">' + profile.days_since_login + ' days</td>' +
                    '<td class="py-4"><span class="text-sm text-gray-400">' + (riskFactors || '-') + '</span></td>';
                tbody.appendChild(row);
            });
        }

        async function refreshData() {
            showLoading();
            try {
                const data = await fetchAnalysis();
                updateDashboard(data);
                showDashboard();
            } catch (error) {
                console.error('Error:', error);
                showError(error.message);
            }
        }

        refreshData();
        setInterval(refreshData, 5 * 60 * 1000);
    </script>
</body>
</html>`