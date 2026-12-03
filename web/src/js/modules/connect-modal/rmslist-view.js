import $ from 'jquery';

const ATLAS_URL = 'https://atlas.openrms.dev/';
// '' = the list source from the config, until the user touches the checkbox.
const SOURCE_KEY = 'pat_rmslist_source';
import { PredictionPopover } from './prediction-popover';
import { PredictionModal } from './prediction-modal';

class RmslistView {
  constructor(scanList) {
    this.scanList = scanList;
    this.predictionPopover = new PredictionPopover();
    this.predictionModal = new PredictionModal();
    this.rmslistData = [];
    this.filteredData = [];
    this.itemsShown = 0;
    this.itemsPerLoad = 100;
    this.hideLinkQuality = true;
    this.onRowClick = null;
  }

  init() {
    this.initAtlasCheckbox();
    $('#targetFilterInput').on('input', () => this.filterRmslist());
    $('#loadmore-btn').click(() => {
      this.loadMoreItems();
    });

    $('#updateRmslistButton').click((e) => {
      $(e.target).prop('disabled', true);
      this.updateRmslist(true);
    });

    $('#modeSearchSelect').change(() => {
      this.updateRmslist();
    });

    $('#bandSearchSelect').change(() => {
      this.updateRmslist();
    });

    $('#rmslist-container').on('shown.bs.collapse', () => {
      this.updateRmslist();
    });

    $('#rmslist-container').on('hidden.bs.collapse', () => {
      this.reset();
    });
  }

  initAtlasCheckbox() {
    const checkbox = $('#useAtlasInput');
    $('#useAtlasLabel').tooltip({ container: 'body', trigger: 'hover' });
    // Keyboard users get the same tooltip.
    checkbox.on('focus blur', (e) => $('#useAtlasLabel').tooltip(e.type === 'focus' ? 'show' : 'hide'));

    const saved = localStorage.getItem(SOURCE_KEY);
    if (saved) {
      checkbox.prop('checked', saved === 'atlas');
    } else {
      $.getJSON('/api/config', (config) => {
        checkbox.prop('checked', (config.rms_list_url || '').startsWith(ATLAS_URL));
      });
    }
    checkbox.change(() => {
      localStorage.setItem(SOURCE_KEY, checkbox.prop('checked') ? 'atlas' : 'no-atlas');
      this.updateRmslist();
    });
  }

  listSource() {
    return localStorage.getItem(SOURCE_KEY) || '';
  }

  reset() {
    $('#rmslist-container').collapse('hide');
    this.rmslistData = [];
    this.filteredData = [];
    this.itemsShown = 0;
    $('#rmslist tbody').empty();
    $('#rmslist-loadmore').hide();
    this.predictionModal.remove();
    this.predictionPopover.destroyAll();
  }

  onTransportChange(transport) {
    // Update rmslist view based on transport
    switch (transport) {
      case 'ardop':
      case 'pactor':
      case 'varafm':
      case 'varahf':
        $('#modeSearchSelect').val(transport);
        break;
      case 'ax25':
      case 'ax25+linux':
      case 'ax25+agwpe':
      case 'ax25+serial-tnc':
        $('#modeSearchSelect').val('packet');
        break;
      default:
        return;
    }
    $('#modeSearchSelect').selectpicker('refresh');

    // Refresh the RMS list with the new filter
    this.updateRmslist();
  }

  updateRmslist(forceDownload) {
    let tbody = $('#rmslist tbody');

    this.predictionModal.remove();
    this.predictionPopover.destroyAll();

    let params = {
      mode: $('#modeSearchSelect').val(),
      band: $('#bandSearchSelect').val(),
      'force-download': forceDownload === true,
      source: this.listSource(),
    };

    $.ajax({
      method: 'GET',
      url: '/api/rmslist',
      dataType: 'json',
      data: params,
      beforeSend: () => {
        tbody.empty();
        $('#rmslistSpinner').show();
        $('#rmslist-loadmore').hide();
      },
      success: (data) => {
        this.rmslistData = data;
        this.itemsShown = 0;
        this.filterRmslist();
        this.updateModeOptions();
      },
      error: (xhr) => {
        this.rmslistData = [];
        this.filterRmslist();
        const message = 'Could not get the gateway list: ' + (xhr.responseText || xhr.statusText);
        tbody.append($('<tr>').append($('<td colspan="6" class="text-danger">').text(message)));
      },
      complete: () => {
        $('#rmslistSpinner').hide();
        $('#updateRmslistButton').prop('disabled', false);
      },
    });
  }

  // Add filter options for modes in the list beyond the fixed ones.
  updateModeOptions() {
    $.getJSON('/api/rmslist/modes', { source: this.listSource() }, (modes) => {
      const select = $('#modeSearchSelect');
      const selected = select.val();
      select.find('option[data-extra]').not(':selected').remove();
      (modes || []).forEach((mode) => {
        const value = mode.toLowerCase();
        if (select.find('option').filter((_, o) => o.value === value).length === 0) {
          select.find('optgroup').append($('<option data-extra>').val(value).text(mode));
        }
      });
      select.val(selected).selectpicker('refresh');
    });
  }

  filterRmslist() {
    const filterText = $('#targetFilterInput').val().toLowerCase();
    this.filteredData = this.rmslistData.filter(rms =>
      rms.callsign.toLowerCase().startsWith(filterText)
    );
    this.itemsShown = Math.min(this.itemsPerLoad, this.filteredData.length);
    this.hideLinkQuality = this.filteredData.every(rms => rms.prediction == null);

    const initialData = this.filteredData.slice(0, this.itemsShown);
    this.renderRmslist(initialData, this.hideLinkQuality);
    this.updateLoadMoreControls();
  }

  loadMoreItems() {
    const currentItems = this.itemsShown;
    this.itemsShown = Math.min(this.itemsShown + this.itemsPerLoad, this.filteredData.length);
    const newItems = this.filteredData.slice(currentItems, this.itemsShown);
    this.appendToRmslist(newItems);
    this.updateLoadMoreControls();
  }

  updateLoadMoreControls() {
    $('#showing-count').text(this.itemsShown);
    $('#total-results').text(this.filteredData.length);

    const hasMore = this.itemsShown < this.filteredData.length;
    $('#loadmore-btn').toggle(hasMore);
    $('#rmslist-loadmore').toggle(this.filteredData.length > 0);
  }

  appendToRmslist(data) {
    this.renderRmslistRows(data, this.hideLinkQuality);
  }

  renderRmslist(data, hideLinkQuality) {
    let tbody = $('#rmslist tbody');
    tbody.empty();
    $('.link-quality-column').toggle(!hideLinkQuality);
    this.renderRmslistRows(data, hideLinkQuality);
  }

  renderRmslistRows(data, hideLinkQuality) {
    let tbody = $('#rmslist tbody');

    data.forEach((rms) => {
      // Ticking must not select the row, which would tune the radio.
      const scanCell = $('<td>').click((e) => e.stopPropagation());
      if (rms.url) {
        scanCell.append($('<input type="checkbox" class="scan-select">')
          .attr('aria-label', `Add ${rms.callsign} ${rms.modes} ${rms.dial.desc} to the stations to try`)
          .data('url', rms.url)
          .prop('checked', this.scanList.has(rms.url))
          .change((e) => this.scanList.set(rms.url, e.target.checked)));
      }
      let tr = $('<tr>')
        .append(scanCell)
        .append($('<td class="text-left">').text(rms.callsign))
        .append($('<td class="text-left">').text(rms.distance.toFixed(0) + ' km'))
        .append($('<td class="text-left">').text(rms.modes))
        .append($('<td class="text-right">').text(rms.dial.desc));

      let linkQualityCell = $('<td class="text-right link-quality-cell">');
      if (hideLinkQuality) {
        linkQualityCell.hide();
      } else {
        let linkQualityText = rms.prediction == null ? 'N/A' : rms.prediction.link_quality + '%';
        let span = $('<span>').text(linkQualityText);
        if (rms.prediction) {
          span.css('cursor', 'pointer').css('border-bottom', '1px dotted #337ab7');
          if (rms.prediction.output_values) {
            this.predictionPopover.attach(span, rms.prediction.output_values);
          }
          if (rms.prediction.output_raw) {
            span.on('click', (e) => {
              e.stopPropagation();
              e.preventDefault();
              this.predictionPopover.hide(span);
              this.predictionModal.show(rms.callsign, rms.prediction.output_raw);
              return false;
            });
          }
        }
        linkQualityCell.append(span);
      }
      tr.append(linkQualityCell);

      tr.click((e) => {
        tbody.find('.active').removeClass('active');
        tr.addClass('active');
        if (this.onRowClick) {
          this.onRowClick(rms.url);
        }
      });
      tbody.append(tr);
    });
  }
}

export { RmslistView };
