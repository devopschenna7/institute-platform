pipeline{
    agent any 
    tools {
       nodejs 'node-24'
       go 'go-1.25'
    }
    stages{
        stage("cloning the code"){
            steps{
                git branch: 'main', changelog: false, credentialsId: 'gitHubCreds', poll: false, url: 'https://github.com/devopschenna7/institute-platform.git'
            }
        }
        stage("compile frontend"){
            steps{
                sh """
                   cd frontend 
                   npm ci 
                   npm run build
                """
            }
        }
        stage("compile backend"){
            steps{
                sh """
                   cd backend
                   go build -o app ./cmd/api
                """
            }
        }
    }
}