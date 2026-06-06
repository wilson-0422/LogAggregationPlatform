document.addEventListener('DOMContentLoaded', function() {
    renderLevelChart();
    renderTrendChart();
    renderSourceChart();
});

function renderLevelChart() {
    var canvas = document.getElementById('levelChart');
    if (!canvas || !window.levelDist) return;

    var labels = window.levelDist.map(function(d) { return d.level; });
    var data = window.levelDist.map(function(d) { return d.count; });
    var colors = {
        'DEBUG': '#6c757d',
        'INFO': '#0d6efd',
        'WARN': '#ffc107',
        'ERROR': '#dc3545',
        'FATAL': '#212529'
    };

    new Chart(canvas, {
        type: 'doughnut',
        data: {
            labels: labels,
            datasets: [{
                data: data,
                backgroundColor: labels.map(function(l) { return colors[l] || '#6c757d'; }),
                borderWidth: 1
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: { position: 'bottom' }
            }
        }
    });
}

function renderTrendChart() {
    var canvas = document.getElementById('trendChart');
    if (!canvas || !window.hourlyTrend) return;

    var labels = window.hourlyTrend.map(function(d) { return d.hour; });
    var data = window.hourlyTrend.map(function(d) { return d.count; });

    new Chart(canvas, {
        type: 'line',
        data: {
            labels: labels,
            datasets: [{
                label: '日志数量',
                data: data,
                borderColor: '#0d6efd',
                backgroundColor: 'rgba(13, 110, 253, 0.1)',
                fill: true,
                tension: 0.4,
                pointRadius: 3
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: { display: false }
            },
            scales: {
                x: { ticks: { maxTicksLimit: 12 } },
                y: { beginAtZero: true }
            }
        }
    });
}

function renderSourceChart() {
    var canvas = document.getElementById('sourceChart');
    if (!canvas || !window.sourceDist) return;

    var labels = window.sourceDist.map(function(d) { return d.source; });
    var data = window.sourceDist.map(function(d) { return d.count; });

    var backgroundColors = [
        '#0d6efd', '#6610f2', '#6f42c1', '#d63384',
        '#dc3545', '#fd7e14', '#ffc107', '#198754'
    ];

    new Chart(canvas, {
        type: 'bar',
        data: {
            labels: labels,
            datasets: [{
                label: '日志数量',
                data: data,
                backgroundColor: backgroundColors.slice(0, labels.length),
                borderWidth: 0
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: { display: false }
            },
            scales: {
                y: { beginAtZero: true }
            }
        }
    });
}