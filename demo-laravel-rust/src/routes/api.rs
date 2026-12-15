use laravel::prelude::*;

use crate::http::handlers::{categories, contents};

/// API routes answer under `/api`, and their errors are always JSON.
pub fn routes(route: &mut Router) {
    route.get("/contents", contents::index);
    route.get("/contents/{content}", contents::show);
    route.put("/contents/{content}", contents::update);

    route.get("/categories", categories::index);
}
