// The adventure page's two enhancements, both opted into by markup:
//
// - form[data-locate] is the location check. Its submit waits for the
//   device's position, fills the hidden latitude, longitude and accuracy
//   fields, and only then posts the form; without a position it says why
//   in [data-locate-status]. High accuracy first, then a coarser fix if
//   that times out, as the Rails app did.
// - [data-countdown] counts down to the next hint and, at zero, enables
//   the button marked [data-countdown-unlocks].
//
// Listeners are delegated from document, so a swapped region keeps them.
(function () {
  "use strict";

  var tips = {
    1: ["Location Permission Denied", "You denied the request for geolocation.", [
      "Enable Location Services/GPS on your device",
      "Move to an area with better GPS signal (outdoors, near a window)",
      "Enable Wi-Fi and cellular network location",
      "On mobile: Check Settings → Privacy → Location Services"]],
    2: ["Location Unavailable", "Location information is unavailable.", [
      "Enable Location Services/GPS on your device",
      "Move to an area with better GPS signal",
      "Enable Wi-Fi and cellular network location"]],
    3: ["Location Request Timed Out", "The location request took too long.", [
      "Move to an open area with a clear view of the sky",
      "Wait a few seconds and try again",
      "Ensure Wi-Fi or cellular data is enabled"]]
  };

  function statusFor(form) {
    return form.parentNode.querySelector("[data-locate-status]");
  }

  // kind is the Rails status box: error, closer (a warning) or cold.
  function say(form, title, body, items, kind) {
    var status = statusFor(form);
    if (!status) return;
    status.replaceChildren();
    var box = document.createElement("div");
    box.className = "status status-" + (kind || "cold");
    var heading = document.createElement("p");
    heading.textContent = title;
    box.appendChild(heading);
    if (body) {
      var text = document.createElement("p");
      text.textContent = body;
      box.appendChild(text);
    }
    if (items && items.length) {
      var list = document.createElement("ul");
      items.forEach(function (item) {
        var entry = document.createElement("li");
        entry.textContent = item;
        list.appendChild(entry);
      });
      box.appendChild(list);
    }
    status.appendChild(box);
  }

  function fill(form, position) {
    form.elements.latitude.value = position.coords.latitude;
    form.elements.longitude.value = position.coords.longitude;
    form.elements.accuracy.value = position.coords.accuracy;
    form.dataset.located = "1";
    form.requestSubmit(form.querySelector("button[type=submit]"));
  }

  function locate(form, precise) {
    navigator.geolocation.getCurrentPosition(
      function (position) { fill(form, position); },
      function (error) {
        if (error.code === error.TIMEOUT && precise) {
          say(form, "High accuracy GPS timed out. Trying with standard accuracy...",
            "", [], "closer");
          locate(form, false);
          return;
        }
        delete form.dataset.locating;
        var tip = tips[error.code] || ["Unknown Location Error",
          "An unexpected error occurred while trying to get your location.",
          ["Refresh the page", "Check your browser and device location settings"]];
        say(form, tip[0], tip[1], tip[2], "error");
      },
      { enableHighAccuracy: precise, timeout: precise ? 15000 : 30000,
        maximumAge: precise ? 0 : 60000 });
  }

  document.addEventListener("submit", function (event) {
    var form = event.target;
    if (!form.matches || !form.matches("form[data-locate]")) return;
    if (form.dataset.located) return;
    event.preventDefault();
    if (!("geolocation" in navigator)) {
      say(form, "Geolocation is not supported by your browser.", "", [],
        "error");
      return;
    }
    if (form.dataset.locating) return;
    form.dataset.locating = "1";
    say(form, "Finding your position…");
    locate(form, true);
  });

  function tick() {
    document.querySelectorAll("[data-countdown]").forEach(function (note) {
      var left = Date.parse(note.dataset.countdown) - Date.now();
      if (left > 0) {
        var minutes = Math.floor(left / 60000);
        var seconds = Math.floor((left % 60000) / 1000);
        note.textContent = "Next hint in " +
          (minutes > 0 ? minutes + "m " : "") + seconds + "s";
        return;
      }
      note.hidden = true;
      var box = note.parentNode;
      var button = box && box.querySelector("[data-countdown-unlocks]");
      if (button) button.disabled = false;
    });
  }

  if (document.querySelector("[data-countdown]")) {
    tick();
    setInterval(tick, 1000);
  }
})();
