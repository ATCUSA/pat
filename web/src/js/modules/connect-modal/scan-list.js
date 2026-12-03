import URI from 'urijs';
import $ from 'jquery';

// kHz, from app/freq.go
const BANDS = {
  '160m': [1800, 2000], '80m': [3500, 4000], '60m': [5200, 5500], '40m': [7000, 7300],
  '30m': [10100, 10200], '20m': [14000, 14400], '17m': [18000, 18200], '15m': [21000, 21500],
  '12m': [24800, 25000], '10m': [28000, 30000], '6m': [50000, 54000], '4m': [70000, 70500],
  '2m': [144000, 148000], '1.25m': [219000, 225000], '70cm': [420000, 450000],
};

// The connect URLs to try in order, kept in the browser.
class ScanList {
  constructor(mycall) {
    this.key = `pat_scan_list_${mycall}`;
    try {
      this.urls = JSON.parse(localStorage.getItem(this.key)) || [];
    } catch (e) {
      this.urls = [];
    }
  }

  init() {
    $('#scanClearBtn').click(() => this.save([]));
    this.render();
  }

  has(url) {
    return this.urls.includes(url);
  }

  set(url, selected) {
    if (selected === this.has(url)) {
      return;
    }
    this.save(selected ? [...this.urls, url] : this.urls.filter((u) => u !== url));
  }

  save(urls) {
    this.urls = urls;
    localStorage.setItem(this.key, JSON.stringify(urls));
    this.render();
  }

  // The distinct bands the scan would move between.
  bands(urls) {
    const found = urls.map((url) => parseFloat(URI(url).search(true).freq)).filter((f) => f > 0).map((f) => {
      const band = Object.keys(BANDS).find((b) => f >= BANDS[b][0] && f <= BANDS[b][1]);
      return band || `${f} kHz`;
    });
    return [...new Set(found)];
  }

  // e.g. "K7UNI, 7100.5 kHz (varahf 2750)"
  label(url) {
    const uri = URI(url);
    const query = uri.search(true);
    const target = decodeURIComponent(uri.path().replace(/^\//, '')) || url;
    const freq = query.freq ? `, ${query.freq} kHz` : '';
    return `${target}${freq} (${uri.protocol()}${query.bw ? ` ${query.bw}` : ''})`;
  }

  render() {
    const list = $('#scanListItems').empty();
    this.urls.forEach((url) => {
      const remove = $('<button type="button" class="close" aria-label="Remove from scan list">&times;</button>')
        .click(() => this.set(url, false));
      list.append($('<li>').append(remove, $('<span>').text(this.label(url))));
    });
    $('#scanList').toggle(this.urls.length > 0);
    // A saved list must never be dialed unannounced, so the button says what it will do.
    $('#connect_btn').text(this.urls.length ? `Connect: try ${this.urls.length} in order` : 'Connect');
    $('#connectModal input.scan-select').each((_, box) => {
      box.checked = this.has($(box).data('url'));
    });
  }
}

export { ScanList };
