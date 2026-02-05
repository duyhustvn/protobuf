pub mod pb {
    tonic::include_proto!("orders");
}

use pb::OrderRequest;
use pb::order_service_client::OrderServiceClient;
use tonic::Request;

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    // connect to gRPC server
    let addr = "http://127.0.0.1:50051";
    let mut client = OrderServiceClient::connect(addr).await?;

    let request = Request::new(OrderRequest { order_id: 1234 });

    let response = client.get_order_status(request).await?;

    println!("Response: {:?}", response.into_inner());

    Ok(())
}
