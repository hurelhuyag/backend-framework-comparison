use serde::Serialize;

use crate::models::Content;
use crate::responses::CategoryResponse;

#[derive(Serialize)]
pub struct ContentResponse {
    pub id: i64,
    pub category_id: Option<i64>,
    pub content: String,
    pub category: Option<CategoryResponse>,
}

#[derive(Serialize)]
pub struct ContentPageResponse {
    pub page: u64,
    pub size: u64,
    pub contents: Vec<ContentResponse>,
}

impl From<&Content> for ContentResponse {
    fn from(content: &Content) -> Self {
        Self {
            id: content.id,
            category_id: content.category_id,
            content: content.content.clone(),
            category: content.category.as_ref().map(Into::into),
        }
    }
}
