// Print the current view. utilities.css holds the print rules: no navigation, no controls,
// sources unfolded, ink friendly colours.

export function printView() {
  for (const details of document.querySelectorAll('#main details:not([open])')) {
    details.dataset.printOpened = 'true';
    details.open = true;
  }
  addEventListener('afterprint', () => {
    for (const details of document.querySelectorAll('[data-print-opened]')) {
      details.open = false;
      delete details.dataset.printOpened;
    }
  }, { once: true });
  print();
}
