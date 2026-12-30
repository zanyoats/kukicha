import registerListeningGenres from "./listening-genres.js";
import registerListeningHours from "./listening-hours.js";
import registerListening from "./listening.js";
import registerAdd from "./add.js";
import registerRoots from "./roots.js";
import registerInfoPopup from "./info-popup.js";
import { up } from "./unpoly.js";
import registerAuth from "./auth.js";
import registerPlayerControls from "./player-controls.js";
import registerPlayerEngine from "./player-engine.js";
import registerAlbumCover from "./album-cover.js";
import registerAlbumPage from "./album-page.js";
import registerPlayerQueuePanel from "./player-queue-panel.js";
import registerMetadataOverrides from "./metadata-overrides.js";
import registerAmendments from "./amendments.js";
import registerUnrecognizedTracks from "./unrecognized-tracks.js";
import registerArtistRules from "./artist-rules.js";
import registerArtwork from "./artwork.js";
import registerLibraryJob from "./library-job.js";
import registerJobStatus from "./job-status.js";
import registerRequestErrors from "./request-errors.js";

up.log.config.banner = false;
up.history.config.restoreTargets = ["[up-main]"];
up.network.config.autoCache = () => false;

registerAuth(up);
registerRequestErrors(up);
registerArtwork(up);
registerPlayerEngine(up);
registerPlayerControls(up);
registerAlbumCover(up);
registerAlbumPage(up);
registerPlayerQueuePanel(up);
registerArtistRules(up);
registerUnrecognizedTracks(up);
registerMetadataOverrides(up);
registerAmendments(up);
registerLibraryJob(up);
registerJobStatus(up);
registerAdd(up);
registerRoots(up);
registerInfoPopup(up);

registerListening(up);

registerListeningHours(up);

registerListeningGenres(up);
