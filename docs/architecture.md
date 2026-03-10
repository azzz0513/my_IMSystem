# Architecture Diagram

This diagram represents the architecture of the `my_IMSystem` project, including services, dependencies, and data flows.

## System Topology

```mermaid
graph TD
    %% Clients
    Client([Client / User])

    %% Gateway
    subgraph Gateway ["API Gateway"]
        APISIX["APISIX (Port: 9080)"]
    end

    %% Services Layer
    subgraph Services ["Microservices (Container Apps)"]
        direction TB
        
        %% User Domain
        subgraph UserDomain [User Domain]
            UserAPI["user-api (Port: 8888)"]
            UserRPC["user-rpc (Port: 8081)"]
        end

        %% Social Domain
        subgraph SocialDomain [Social Domain]
            SocialAPI["social-api (Port: 8889)"]
            SocialRPC["social-rpc (Port: 8082)"]
        end

        %% IM Domain
        subgraph IMDomain [IM Domain]
            IMAPI["im-api (Port: 8890)"]
            IMRPC["im-rpc (Port: 8083)"]
            IMWS["im-ws (WebSocket, Port: 10090)"]
        end

        %% Task/Async Domain
        subgraph TaskDomain [Task Domain]
            TaskMQ["task-mq (Consumer, Port: 10091)"]
        end
    end

    %% Infrastructure / Dependencies
    subgraph Infra ["Infrastructure & Dependencies"]
        MySQL[("MySQL (User/Social Data)")]
        Redis[("Redis (Cache/Session)")]
        MongoDB[("MongoDB (Chat Logs)")]
        Kafka[("Kafka (Message Queue)")]
        Etcd[("Etcd (Service Discovery)")]
        ACR["Azure Container Registry"]
    end

    %% Connections - Ingress
    Client -->|HTTP/WS| APISIX
    APISIX -->|/user| UserAPI
    APISIX -->|/social| SocialAPI
    APISIX -->|/im| IMAPI
    APISIX -->|/ws| IMWS

    %% Connections - API to RPC (via Etcd)
    UserAPI -->|gRPC| UserRPC
    SocialAPI -->|gRPC| SocialRPC
    IMAPI -->|gRPC| IMRPC

    %% Connections - Service to Data
    UserRPC --> MySQL
    UserRPC --> Redis
    SocialRPC --> MySQL
    SocialRPC --> Redis
    IMRPC --> MongoDB
    
    %% Connections - IM Flow
    IMWS -->|Push Msg| Kafka
    IMWS -->|Save Log| MongoDB
    
    %% Connections - Async Task Flow
    Kafka -->|Consume| TaskMQ
    TaskMQ -->|Call| SocialRPC
    TaskMQ -->|Save/Read| MongoDB
    TaskMQ -->|Cache| Redis

    %% Service Discovery
    UserRPC -.->|Register| Etcd
    SocialRPC -.->|Register| Etcd
    IMRPC -.->|Register| Etcd

    %% Styling
    classDef service fill:#d4e6f1,stroke:#2874a6,stroke-width:2px;
    classDef db fill:#d5f5e3,stroke:#1e8449,stroke-width:2px;
    classDef gateway fill:#fcf3cf,stroke:#d4ac0d,stroke-width:2px;
    classDef infra fill:#eaecee,stroke:#566573,stroke-width:2px;

    class UserAPI,UserRPC,SocialAPI,SocialRPC,IMAPI,IMRPC,IMWS,TaskMQ service;
    class MySQL,Redis,MongoDB,Kafka,Etcd,ACR db;
    class APISIX gateway;
```

## Service Details

| Service | Type | Port | Dependencies |
|---------|------|------|--------------|
| **apisix** | Gateway | 9080 | - |
| **user-api** | API | 8888 | user-rpc |
| **user-rpc** | RPC | 8081 | MySQL, Redis, Etcd |
| **social-api** | API | 8889 | social-rpc |
| **social-rpc** | RPC | 8082 | MySQL, Redis, Etcd |
| **im-api** | API | 8890 | im-rpc |
| **im-rpc** | RPC | 8083 | MongoDB, Etcd |
| **im-ws** | WebSocket | 10090 | Kafka, MongoDB |
| **task-mq** | Consumer | 10091 | Kafka, Redis, MongoDB, social-rpc |

## Deployment Notes

- **Hosting**: Azure Container Apps (ACA) is recommended for all microservices.
- **Data**: 
  - Azure Database for MySQL
  - Azure Cache for Redis
  - Azure Cosmos DB for MongoDB API (or self-hosted MongoDB on AKS/VM)
  - Azure Event Hubs (Kafka compatible) or Confluent Cloud
- **Registry**: Azure Container Registry (ACR) for storing Docker images.
