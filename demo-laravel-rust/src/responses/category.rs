use serde::Serialize;

use crate::models::Category;

#[derive(Serialize)]
pub struct CategoryResponse {
    pub id: i64,
    pub parent_id: Option<i64>,
    pub name: String,
    pub parent: Option<Box<CategoryResponse>>,
}

impl From<&Category> for CategoryResponse {
    fn from(category: &Category) -> Self {
        Self {
            id: category.id,
            parent_id: category.parent_id,
            name: category.name.clone(),
            // The root's parent is never loaded, because nothing is above it.
            parent: category
                .parent
                .try_loaded()
                .and_then(Option::as_ref)
                .map(|parent| Box::new(parent.into())),
        }
    }
}
