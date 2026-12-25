use laravel::prelude::*;

use crate::models::Category;
use crate::responses::CategoryResponse;

pub async fn index() -> laravel::Result<Json<Vec<CategoryResponse>>> {
    let categories = Category::query()
        .with(Category::parent.with(Category::parent))
        .order_by(Category::id)
        .get()
        .await?;

    Ok(Json(categories.iter().map(Into::into).collect()))
}
