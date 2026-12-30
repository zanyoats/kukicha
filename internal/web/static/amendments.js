import { requestJSON } from "./json-api.js";

export default function registerAmendments(up) {
    up.compiler("[data-amendments]", (form) => {
        const fields = form.querySelector("fieldset");
        const inputs = [...fields.querySelectorAll("input")];
        const status = form.querySelector("[role=status]");
        const error = form.querySelector("[role=alert]");
        const clear = form.querySelector("[data-clear-amendments]");
        const number = (row, name) => {
            const input = row.querySelector(`[name=${name}]`);
            return input.value === "" ? null : input.valueAsNumber;
        };
        const message = (text) => {
            error.hidden = true;
            status.textContent = text;
        };

        return [
            up.on(form, "input", () => message("Unsaved changes.")),
            up.on(form, "reset", () => message("Changes discarded.")),
            up.on(clear, "click", () => {
                for (const input of inputs) input.value = "";
                message("Save to remove all amendments for this album.");
            }),
            up.on(form, "submit", async (event) => {
                event.preventDefault();
                if (fields.disabled) return;
                const tracks = [...form.querySelectorAll("[data-amendment-track]")].map((row) => ({
                    track_id: Number(row.dataset.amendmentTrack),
                    title: row.querySelector("[name=title]").value.trim(),
                    track_number: number(row, "track_number"),
                    disc_number: number(row, "disc_number"),
                }));
                const body = {
                    album_id: Number(form.dataset.amendments),
                    title: form.elements.album_title.value.trim(),
                    tracks,
                };
                message("Saving…");
                fields.disabled = true;
                try {
                    await requestJSON(up, form.action, { method: "PUT", body });
                    for (const input of inputs) {
                        input.value = input.value.trim();
                        input.defaultValue = input.value;
                    }
                    message("Saved. Rebuild to apply.");
                } catch (failure) {
                    status.textContent = "";
                    error.textContent = failure.message;
                    error.hidden = false;
                } finally {
                    fields.disabled = false;
                }
            }),
        ];
    });
}
