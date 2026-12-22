import "@typespec/http";

import "./models/auth.tsp";
import "./models/board.tsp";
import "./models/errors.tsp";
import "./models/learners.tsp";
import "./models/messages.tsp";
import "./models/study.tsp";
import "./models/uploads.tsp";
import "./routes/auth.tsp";
import "./routes/board.tsp";
import "./routes/learners.tsp";
import "./routes/messages.tsp";
import "./routes/study.tsp";
import "./routes/uploads.tsp";

@service(#{ title: "Ippo" })
namespace Ippo;
