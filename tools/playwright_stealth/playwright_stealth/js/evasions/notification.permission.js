log("loading notification.permission.js");

// Headless Chromium forces Notification.permission = "denied" while
// navigator.permissions.query({name: "notifications"}) (via the
// navigator_permissions evasion) mirrors that same "denied" state back —
// a headless-only inconsistency, since a real, permission-undecided desktop
// browser reports "default" / "prompt" on both surfaces. Present the
// pristine, undecided state on both instead.

try {
  if (window.Notification) {
    utils.replaceProperty(Notification, "permission", {
      get() {
        return "default";
      },
    });
  }
} catch (e) {}

try {
  const handler = {
    apply: function (target, ctx, args) {
      const param = (args || [])[0];

      if (param && param.name && param.name === "notifications") {
        const result = { state: "prompt" };
        Object.setPrototypeOf(result, PermissionStatus.prototype);
        return Promise.resolve(result);
      }

      return utils.cache.Reflect.apply(...arguments);
    },
  };

  utils.replaceWithProxy(
    window.navigator.permissions.__proto__, // eslint-disable-line no-proto
    "query",
    handler
  );
} catch (e) {}
