//! The JSON shapes the API returns, mapped from models.

mod category;
mod content;

pub use category::CategoryResponse;
pub use content::{ContentPageResponse, ContentResponse};
