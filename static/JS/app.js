document.addEventListener('DOMContentLoaded', function() {
  // Initialize FullCalendar when DOM is ready
  var calendarEl = document.getElementById('calendar');
  var calendar = new FullCalendar.Calendar(calendarEl, {
    initialView: 'dayGridMonth',             // month view calendar
    events: '/api/entries',                  // fetch events (mood entries) from this URL
    dateClick: function(info) {
      // User clicked an empty date
      openMoodModal(info.dateStr);
    },
    eventClick: function(info) {
      // User clicked an existing event (mood already set for that day)
      openMoodModal(info.event.startStr, info.event);
    },

    eventDidMount: function(info) {
      const mood = info.event.extendedProps.mood || "";
      const note = info.event.extendedProps.note || "";
      const tooltipText = note ? `${mood}: ${note}` : mood;

      // Basic browser tooltip
      info.el.setAttribute("title", tooltipText);

      // Bootstrap tooltip (nicer)
      if (window.bootstrap) {
        const existing = bootstrap.Tooltip.getInstance(info.el);
        if (existing) existing.dispose();
        new bootstrap.Tooltip(info.el, {
          title: tooltipText,
          placement: "top",
          trigger: "hover",
          container: "body"
        });
      }
    }
  });
  calendar.render();

  // Prepare the Bootstrap modal instance
  var moodModalEl = document.getElementById('moodModal');
  var moodModal = new bootstrap.Modal(moodModalEl);

  // Get references to form fields and buttons
  var moodSelect = document.getElementById('moodSelect');
  var noteInput = document.getElementById('noteInput');
  var saveBtn   = document.getElementById('saveBtn');
  var deleteBtn = document.getElementById('deleteBtn');

  var selectedDate = null;  // to keep track of which date we're editing/adding

  // Function to open the modal and populate fields appropriately
  function openMoodModal(dateStr, eventObj) {
    selectedDate = dateStr;
    if (eventObj) {
      // Editing an existing event (we have event data)
      moodSelect.value = eventObj.extendedProps.mood;
      noteInput.value = eventObj.extendedProps.note || "";
      deleteBtn.style.display = "";    // show Delete for existing entry
    } else {
      // Possibly adding new; check if an event exists on that date (avoid duplicate)
      var existingEvent = calendar.getEventById(dateStr);
      if (existingEvent) {
        // If event exists, treat this like editing
        moodSelect.value = existingEvent.extendedProps.mood;
        noteInput.value = existingEvent.extendedProps.note || "";
        deleteBtn.style.display = "";
      } else {
        // Truly new entry
        moodSelect.value = "";        // no mood selected
        noteInput.value = "";
        deleteBtn.style.display = "none";  // hide Delete button
      }
    }
    moodModal.show();
  }

  // Save button: send new/updated entry to server
  saveBtn.addEventListener('click', function() {
    if (!selectedDate) return;  // sanity check
    var mood = moodSelect.value;
    var note = noteInput.value;
    if (!mood) {
      alert("Please select a mood.");
      return;
    }
    // Prepare data and send POST request to save (create/update) the entry
    var entryData = { date: selectedDate, mood: mood, note: note };
    fetch('/api/entry', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(entryData)
    })
    .then(response => {
      if (!response.ok) {
        return response.text().then(text => { throw new Error(text); });
      }
      // If save was successful:
      moodModal.hide();
      calendar.refetchEvents();  // refresh calendar to show new/updated entry
    })
    .catch(error => {
      console.error("Error saving entry:", error);
      alert("Failed to save entry.");
    });
  });

  // Delete button: send request to delete the current entry
  deleteBtn.addEventListener('click', function() {
    if (!selectedDate) return;
    if (!confirm("Delete this entry?")) {
      return;  // user canceled
    }
    // Send DELETE request to remove the entry
    fetch('/api/entry/' + encodeURIComponent(selectedDate), {
      method: 'DELETE'
    })
    .then(response => {
      if (!response.ok) {
        return response.text().then(text => { throw new Error(text); });
      }
      // On success, remove event from calendar and hide modal
      moodModal.hide();
      calendar.refetchEvents();
    })
    .catch(error => {
      console.error("Error deleting entry:", error);
      alert("Failed to delete entry.");
    });
  });
});
