import $ from 'jquery';

// Stations and frequencies that have connected before.
class ConnectHistory {
  constructor(scanList) {
    this.scanList = scanList;
    this.onRowClick = null;
  }

  init(confirmClear) {
    $('#historyClearBtn').click(() => confirmClear(() => this.remove({ all: true })));
    $('#connectModal').on('show.bs.modal', (e) => {
      if (e.target.id === 'connectModal') {
        this.load();
      }
    });
  }

  load() {
    $.getJSON('/api/history')
      .done((entries) => this.render(entries))
      .fail((xhr) => this.render([], xhr.responseText));
  }

  remove(params) {
    $.ajax({ method: 'DELETE', url: '/api/history?' + $.param(params), dataType: 'json' })
      .done((entries) => this.render(entries))
      .fail((xhr) => this.render([], xhr.responseText));
  }

  render(entries, error) {
    const tbody = $('#historyTable tbody').empty();
    $('#history').toggle(entries.length > 0 || !!error);
    if (error) {
      tbody.append($('<tr>').append($('<td colspan="6" class="text-danger">').text(error)));
      return;
    }
    entries.forEach((entry) => {
      const name = `${entry.target} ${entry.freq ? `${entry.freq} kHz` : ''} ${entry.transport}`;
      const tick = $('<input type="checkbox" class="scan-select">')
        .attr('aria-label', `Add ${name} to the stations to try`)
        .data('url', entry.url)
        .prop('checked', this.scanList.has(entry.url))
        .change((e) => this.scanList.set(entry.url, e.target.checked));
      const remove = $('<button type="button" class="close">&times;</button>')
        .attr('aria-label', `Forget ${name}`)
        .attr('title', 'Forget this one')
        .click(() => {
          this.scanList.set(entry.url, false);
          this.remove({ url: entry.url });
        });
      const when = `${new Date(entry.last).toLocaleDateString()} (${entry.count}x${entry.locator ? ` from ${entry.locator}` : ''})`;
      // Ticking or removing must not select the row, which would tune the radio.
      const own = (child) => $('<td>').click((e) => e.stopPropagation()).append(child);
      tbody.append($('<tr style="cursor: pointer;">')
        .append(own(tick))
        .append($('<td>').text(entry.target))
        .append($('<td>').text(`${entry.transport}${entry.bandwidth ? ` ${entry.bandwidth}` : ''}`))
        .append($('<td>').text(entry.freq ? `${entry.freq} kHz` : 'frequency not recorded'))
        .append($('<td>').text(when))
        .append(own(remove))
        .click(() => this.onRowClick(entry.url)));
    });
  }
}

export { ConnectHistory };
