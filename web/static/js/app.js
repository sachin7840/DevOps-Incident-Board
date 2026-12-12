document.addEventListener('DOMContentLoaded', () => {
  const modal = document.getElementById('createModal');
  const updateModal = document.getElementById('updateModal');
  const endpointsModal = document.getElementById('endpointsModal');
  const btnNewIncident = document.getElementById('btnNewIncident');
  const btnEndpoints = document.getElementById('btnEndpoints');
  const closeBtns = document.querySelectorAll('.close-btn');
  const createForm = document.getElementById('createIncidentForm');
  const updateForm = document.getElementById('updateIncidentForm');

  const btnToggleReadiness = document.getElementById('btnToggleReadiness');
  const probeStatusBadge = document.getElementById('probeStatusBadge');
  const probeBadgeText = document.getElementById('probeBadgeText');

  // Endpoints Modal Open
  if (btnEndpoints && endpointsModal) {
    btnEndpoints.addEventListener('click', () => endpointsModal.classList.add('active'));
  }

  // Toggle K8s Readiness Probe Simulator
  if (btnToggleReadiness) {
    btnToggleReadiness.addEventListener('click', async () => {
      try {
        const res = await fetch('/api/toggle-readiness');
        const data = await res.json();
        if (data.ready) {
          probeStatusBadge.classList.remove('unready');
          probeBadgeText.innerText = 'SYSTEM HEALTHY (/ready: 200)';
        } else {
          probeStatusBadge.classList.add('unready');
          probeBadgeText.innerText = '🔴 PROBE UNREADY (/ready: 503)';
        }
      } catch (err) {
        console.error('Failed to toggle probe readiness:', err);
      }
    });
  }

  // Modal handlers
  if (btnNewIncident) {
    btnNewIncident.addEventListener('click', () => modal.classList.add('active'));
  }

  closeBtns.forEach(btn => {
    btn.addEventListener('click', () => {
      if (modal) modal.classList.remove('active');
      if (updateModal) updateModal.classList.remove('active');
      if (endpointsModal) endpointsModal.classList.remove('active');
    });
  });

  window.addEventListener('click', (e) => {
    if (e.target === modal) modal.classList.remove('active');
    if (e.target === updateModal) updateModal.classList.remove('active');
    if (e.target === endpointsModal) endpointsModal.classList.remove('active');
  });

  // Create Incident Form Submission
  if (createForm) {
    createForm.addEventListener('submit', async (e) => {
      e.preventDefault();
      const payload = {
        title: document.getElementById('incTitle').value,
        description: document.getElementById('incDesc').value,
        severity: document.getElementById('incSev').value,
        assignee: document.getElementById('incAssignee').value || 'Unassigned',
        service: document.getElementById('incService').value || 'general-service'
      };

      try {
        const res = await fetch('/api/incidents', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload)
        });

        if (res.ok) {
          modal.classList.remove('active');
          createForm.reset();
          window.location.reload();
        } else {
          const err = await res.json();
          alert('Failed to create incident: ' + (err.error || 'Unknown error'));
        }
      } catch (err) {
        alert('Network error while creating incident.');
      }
    });
  }

  // Unified Filter Handler for both Filter Chips & Metric Cards
  const filterChips = document.querySelectorAll('.filter-chip');
  const metricCards = document.querySelectorAll('.metric-card');
  const incidentItems = document.querySelectorAll('.incident-item');

  function applyFilter(filterName) {
    // Update Filter Chips UI state
    filterChips.forEach(chip => {
      if (chip.getAttribute('data-filter') === filterName) {
        chip.classList.add('active');
      } else {
        chip.classList.remove('active');
      }
    });

    // Update Metric Cards UI state
    metricCards.forEach(card => {
      if (card.getAttribute('data-filter') === filterName) {
        card.classList.add('active-card');
      } else {
        card.classList.remove('active-card');
      }
    });

    // Filter incident queue items
    incidentItems.forEach(item => {
      const sev = item.getAttribute('data-sev');
      const status = item.getAttribute('data-status');

      if (filterName === 'all') {
        item.style.display = 'block';
      } else if (filterName === 'sev1' && sev === 'SEV-1') {
        item.style.display = 'block';
      } else if (filterName === 'open' && status !== 'Resolved') {
        item.style.display = 'block';
      } else if (filterName === 'investigating' && status === 'Investigating') {
        item.style.display = 'block';
      } else if (filterName === 'resolved' && status === 'Resolved') {
        item.style.display = 'block';
      } else {
        item.style.display = 'none';
      }
    });
  }

  // Bind Filter Chips
  filterChips.forEach(chip => {
    chip.addEventListener('click', () => {
      applyFilter(chip.getAttribute('data-filter'));
    });
  });

  // Bind Metric Cards (Clickable Filter Blocks)
  metricCards.forEach(card => {
    card.addEventListener('click', () => {
      applyFilter(card.getAttribute('data-filter'));
    });
  });

  // Incident Item click -> Open Update Modal
  incidentItems.forEach(item => {
    item.addEventListener('click', () => {
      const id = item.getAttribute('data-id');
      const title = item.querySelector('.incident-title-text').innerText;
      const status = item.getAttribute('data-status');
      const sev = item.getAttribute('data-sev');

      document.getElementById('updateIncId').value = id;
      document.getElementById('updateDisplayTitle').innerText = id + ' — ' + title;
      document.getElementById('updateStatus').value = status;
      document.getElementById('updateSev').value = sev;

      updateModal.classList.add('active');
    });
  });

  // Update Form Submission
  if (updateForm) {
    updateForm.addEventListener('submit', async (e) => {
      e.preventDefault();
      const id = document.getElementById('updateIncId').value;
      const payload = {
        status: document.getElementById('updateStatus').value,
        severity: document.getElementById('updateSev').value,
        assignee: document.getElementById('updateAssignee').value || 'On-Call SRE',
        note: document.getElementById('updateNote').value
      };

      try {
        const res = await fetch('/api/incidents/' + id, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload)
        });

        if (res.ok) {
          updateModal.classList.remove('active');
          window.location.reload();
        } else {
          const err = await res.json();
          alert('Failed to update incident: ' + (err.error || 'Unknown error'));
        }
      } catch (err) {
        alert('Network error while updating incident.');
      }
    });
  }
});
